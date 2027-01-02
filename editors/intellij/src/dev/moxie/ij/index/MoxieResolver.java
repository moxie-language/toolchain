package dev.moxie.ij.index;

import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.tree.IElementType;
import com.intellij.psi.util.PsiTreeUtil;
import dev.moxie.ij.psi.MoxieElementTypes;
import org.jetbrains.annotations.Nullable;

import java.util.ArrayList;
import java.util.List;

/**
 * Resolves a name to the declaration it means.
 *
 * <p>Three steps, in the order the language resolves them: a selector's member
 * through the file's own import of that qualifier, then the file's package, and
 * nothing else. What it deliberately does not do is guess: an unresolved name
 * answers null and the caller keeps whatever syntactic rule it had.
 */
public final class MoxieResolver {
    private static final java.util.Map<String, java.util.regex.Pattern> LOCAL_TYPE_PATTERN =
            new java.util.concurrent.ConcurrentHashMap<>();
    private static final java.util.Map<String, java.util.regex.Pattern> ASSIGN_PATTERN =
            new java.util.concurrent.ConcurrentHashMap<>();
    private final MoxieSourceIndex index;

    public MoxieResolver(MoxieSourceIndex index) {
        this.index = index;
    }

    /** The index this resolver reads, for callers that need its type tables. */
    public MoxieSourceIndex index() {
        return index;
    }

    /** The declaration an identifier names, or null. */
    public @Nullable MoxieDecl resolve(PsiElement element) {
        if (element == null || element.getNode() == null || index == null) {
            return null;
        }
        PsiFile file = element.getContainingFile();
        if (file == null || file.getVirtualFile() == null) {
            return null;
        }
        String name = element.getText();
        if (name.isEmpty()) {
            return null;
        }
        PsiElement prev = prevSignificant(element);
        if (prev != null && ".".equals(prev.getText())) {
            PsiElement qualifier = prevSignificant(prev);
            if (qualifier == null) {
                return null;
            }
            String importPath = importPathFor(file, qualifier.getText());
            String dir = importPath == null ? null : index.resolveImportPath(importPath);
            if (dir == null) {
                // A bare qualifier: this tree writes `fmt.Sprint` and
                // `codec.Envelope` without importing them.
                dir = index.dirForQualifier(qualifier.getText());
            }
            if (dir == null) {
                // A field of the receiver's struct type. This is what Ctrl-click means on a
                // field use - `ev.CreatedAt` should land on the field in `type E struct`, not
                // on the field's TYPE and not on nothing. Answered before the type-shaped
                // fallbacks below, because the declaration is more specific than its type.
                MoxieDecl field = index.fieldDecl(typeOf(qualifier), name);
                if (field != null) {
                    return field;
                }
                // A member of a value. Its TYPE is the first thing to ask about: a field of a
                // function type (`Chk` in a LevelPrinter) is declared as a type, and that
                // declaration is the answer for both the name and its colour.
                String memberType = memberType(element);
                if (memberType != null) {
                    MoxieDecl declared = findTypeInImports(file, memberType);
                    if (declared != null) {
                        return declared;
                    }
                }
                // Otherwise the package's own namespace: a method declared here is what
                // `l.SetLoggers` names, and the scanner records methods under their bare name.
                return index.find(index.dirOf(file.getVirtualFile()), name);
            }
            return index.find(dir, name);
        }
        return index.find(index.dirOf(file.getVirtualFile()), name);
    }

    /**
     * Where the name resolves to as a file and offset, for navigation. The offset is
     * the declaration's own token, so the caret lands on the name.
     */
    public @Nullable MoxieDecl declarationOf(PsiElement element) {
        return resolve(element);
    }

    /**
     * The type of the struct field a selector member names, or null.
     *
     * <p>`l.F.Chk`: `l` is declared `*Log`, `Log.F` is a field of type
     * `LevelPrinter`, and `LevelPrinter.Chk` is a field whose type is the function
     * type `Chk`. The chain is walked from the base identifier outwards, using the
     * index's struct tables, so a field of a function type can be told from a field
     * of a struct type without a type checker.
     */
    public @Nullable String memberType(PsiElement member) {
        PsiElement prev = prevSignificant(member);
        if (prev == null || !".".equals(prev.getText())) {
            return null;
        }
        PsiElement receiver = prevSignificant(prev);
        if (receiver == null) {
            return null;
        }
        String structType = typeOf(receiver);
        return index.fieldType(structType, member.getText());
    }

    /** The type of a name or selector chain, or null. */
    public @Nullable String typeOf(PsiElement element) {
        if (element == null || element.getNode() == null) {
            return null;
        }
        String name = element.getText();
        PsiElement prev = prevSignificant(element);
        if (prev != null && ".".equals(prev.getText())) {
            PsiElement receiver = prevSignificant(prev);
            String structType = typeOf(receiver);
            return index.fieldType(structType, name);
        }
        String declared = index.varType(name);
        if (declared != null) {
            return stripPointer(declared);
        }
        return localTypeCached(element, name);
    }

    private static String stripPointer(String type) {
        return type != null && type.startsWith("*") ? type.substring(1) : type;
    }

    /**
     * The type a local is introduced with: `l := &Log{}`, `l := Log{}`, `l *Log`.
     * A text scan of one file is enough here and avoids parsing every statement
     * list; a name with no such declaration answers null.
     */
    /**
     * The local-type answer, cached per file and name. The underlying lookup walks the
     * enclosing function and, failing that, scans the file text; without a cache that is
     * a full file scan per identifier, which is where the CPU went.
     */
    private @Nullable String localTypeCached(PsiElement element, String name) {
        PsiFile file = element.getContainingFile();
        if (file == null) {
            return null;
        }
        java.util.Map<String, String> table =
                com.intellij.psi.util.CachedValuesManager.getCachedValue(file, LOCALS, () ->
                        com.intellij.psi.util.CachedValueProvider.Result
                                .create(new java.util.HashMap<String, String>(), file));
        if (table.containsKey(name)) {
            String cached = table.get(name);
            return cached.isEmpty() ? null : cached;
        }
        String found = localType(element, name);
        table.put(name, found == null ? "" : found);
        return found;
    }

    private static final com.intellij.openapi.util.Key<
            com.intellij.psi.util.CachedValue<java.util.Map<String, String>>> LOCALS =
            com.intellij.openapi.util.Key.create("moxie.localTypes");

    private @Nullable String localType(PsiElement element, String name) {
        PsiFile file = element.getContainingFile();
        if (file == null) {
            return null;
        }
        // A parameter or named result: its PARAM/RESULT node names one identifier and
        // then its type. This is structural, so a name that also appears in a comment
        // or inside a longer word cannot be mistaken for a declaration.
        PsiElement func = element.getParent();
        while (func != null && (func.getNode() == null
                || func.getNode().getElementType() != MoxieElementTypes.FUNC_DECL)) {
            func = func.getParent();
        }
        if (func == null) {
            return null;
        }
        for (PsiElement decl : PsiTreeUtil.findChildrenOfType(func, PsiElement.class)) {
            if (decl.getNode() == null) {
                continue;
            }
            IElementType kind = decl.getNode().getElementType();
            if (kind != MoxieElementTypes.PARAM && kind != MoxieElementTypes.RESULT) {
                continue;
            }
            int nameEnd = -1;
            for (PsiElement leaf : PsiTreeUtil.findChildrenOfType(decl, PsiElement.class)) {
                if (leaf.getNode() == null) {
                    continue;
                }
                if (leaf.getNode().getElementType() == MoxieElementTypes.NAME_DECL
                        && name.equals(leaf.getText())) {
                    nameEnd = leaf.getTextRange().getEndOffset();
                    break;
                }
            }
            if (nameEnd < 0) {
                continue;
            }
            // The type is the first identifier AFTER the declared name: the name is
            // itself an identifier leaf inside NAME_DECL, so a plain traversal order
            // returns the name and not its type.
            for (PsiElement leaf : PsiTreeUtil.findChildrenOfType(decl, PsiElement.class)) {
                if (leaf.getNode() == null
                        || leaf.getNode().getElementType() != dev.moxie.ij.lexer.MoxieTokens.IDENTIFIER
                        || leaf.getTextRange().getStartOffset() < nameEnd) {
                    continue;
                }
                return leaf.getText();
            }
        }
        return localTypeFromAssignment(file, element, name);
    }

    /**
     * `l := <expr>` inside a body: the type that expression has, where the index can say.
     *
     * <p>The old form read the first identifier after `:=`, which is the type for `&Log{}` and
     * is the *package* for `lol.Main.Check` - the assignment these accessor packages are built
     * from. A chain is walked through the package's own variable types and the struct field
     * types instead, so `l` is a `Check` and `l.F` is a `LevelPrinter`.
     */
    private @Nullable String localTypeFromAssignment(PsiFile file, PsiElement element, String name) {
        java.util.regex.Matcher m = ASSIGN_PATTERN
                .computeIfAbsent(name, n -> java.util.regex.Pattern.compile(
                        "\\b" + java.util.regex.Pattern.quote(n) + "\\s*:=\\s*([^\\n;]+)"))
                .matcher(file.getText());
        while (m.find()) {
            if (m.start() < element.getTextRange().getStartOffset()) {
                return typeOfExpr(file, m.group(1));
            }
        }
        return null;
    }

    /** The type of a small expression, or null when the index cannot say. */
    private @Nullable String typeOfExpr(PsiFile file, String expr) {
        String e = expr.trim();
        while (e.startsWith("&") || e.startsWith("*")) {
            e = e.substring(1).trim();
        }
        int brace = e.indexOf('{');
        if (brace >= 0) {
            return trailingIdent(e.substring(0, brace));
        }
        if (e.indexOf('(') >= 0) {
            // A call: whatever it returns is a signature's business, not a name index's.
            return null;
        }
        String[] parts = e.split("\\.");
        int start = 0;
        if (parts.length > 1 && importPathFor(file, parts[0]) != null) {
            // A qualified name: the first segment is the package.
            start = 1;
        }
        if (start >= parts.length) {
            return null;
        }
        String t = index.varType(parts[start]);
        for (int i = start + 1; i < parts.length && t != null; i++) {
            t = index.fieldType(stripPointer(t), parts[i]);
        }
        return t;
    }

    private static @Nullable String trailingIdent(String text) {
        java.util.regex.Matcher m = java.util.regex.Pattern
                .compile("([A-Za-z_][A-Za-z0-9_]*)\\s*$").matcher(text.trim());
        return m.find() ? m.group(1) : null;
    }

    /** The import path a qualifier names in this file, or null. */
    static @Nullable String importPathFor(PsiFile file, String qualifier) {
        for (String[] spec : imports(file)) {
            if (spec[0].equals(qualifier)) {
                return spec[1];
            }
        }
        return null;
    }

    private static final com.intellij.openapi.util.Key<
            com.intellij.psi.util.CachedValue<List<String[]>>> IMPORT_TABLE =
            com.intellij.openapi.util.Key.create("moxie.importTable");

    /**
     * Every import of a file as {local name, path}, cached on the file.
     *
     * <p>Uncached this walked the whole file's PSI per qualifier, which for a member
     * expression is once per identifier: the cost that made the editor busy.
     */
    public static List<String[]> imports(PsiFile file) {
        return com.intellij.psi.util.CachedValuesManager.getCachedValue(file, IMPORT_TABLE,
                () -> com.intellij.psi.util.CachedValueProvider.Result.create(scanImports(file), file));
    }

    private static List<String[]> scanImports(PsiFile file) {
        List<String[]> out = new ArrayList<>();
        for (PsiElement spec : PsiTreeUtil.findChildrenOfType(file, PsiElement.class)) {
            if (spec.getNode() == null
                    || spec.getNode().getElementType() != MoxieElementTypes.IMPORT_SPEC) {
                continue;
            }
            String text = spec.getText().trim();
            int quote = text.indexOf('"');
            if (quote < 0) {
                continue;
            }
            int close = text.lastIndexOf('"');
            if (close <= quote) {
                continue;
            }
            String path = text.substring(quote + 1, close);
            String alias = text.substring(0, quote).trim();
            String local;
            if (!alias.isEmpty()) {
                local = alias;
            } else {
                int slash = path.lastIndexOf('/');
                local = slash < 0 ? path : path.substring(slash + 1);
            }
            if (!local.isEmpty()) {
                out.add(new String[]{local, path});
            }
        }
        return out;
    }

    static @Nullable PsiElement prevSignificant(PsiElement element) {
        PsiElement e = element.getPrevSibling();
        while (e != null && isTrivial(e)) {
            e = e.getPrevSibling();
        }
        return e;
    }

    private static boolean isTrivial(PsiElement e) {
        if (e.getNode() == null) {
            return false;
        }
        if (e.getNode().getElementType() == com.intellij.psi.TokenType.WHITE_SPACE) {
            return true;
        }
        String t = e.getText();
        return t.isBlank()
                || e.getNode().getElementType() == dev.moxie.ij.lexer.MoxieTokens.LINE_COMMENT
                || e.getNode().getElementType() == dev.moxie.ij.lexer.MoxieTokens.BLOCK_COMMENT;
    }

    /** The declaration of a named type among this file's imports, or its own directory. */
    private @Nullable MoxieDecl findTypeInImports(PsiFile file, String typeName) {
        MoxieDecl local = index.find(index.dirOf(file.getVirtualFile()), typeName);
        if (local != null) {
            return local;
        }
        for (String[] spec : imports(file)) {
            String dir = index.resolveImportPath(spec[1]);
            if (dir == null) {
                continue;
            }
            MoxieDecl found = index.find(dir, typeName);
            if (found != null) {
                return found;
            }
        }
        return null;
    }
}
