package dev.moxie.ij.highlight;

import com.intellij.lang.annotation.AnnotationHolder;
import com.intellij.lang.annotation.Annotator;
import com.intellij.lang.annotation.HighlightSeverity;
import com.intellij.openapi.editor.DefaultLanguageHighlighterColors;
import com.intellij.openapi.editor.colors.TextAttributesKey;
import com.intellij.openapi.util.Key;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiFile;
import com.intellij.psi.tree.IElementType;
import com.intellij.psi.util.CachedValue;
import com.intellij.psi.util.CachedValueProvider;
import com.intellij.psi.util.CachedValuesManager;
import com.intellij.psi.util.PsiTreeUtil;
import dev.moxie.ij.lexer.MoxieTokenType;
import dev.moxie.ij.lexer.MoxieTokens;
import dev.moxie.ij.psi.MoxieElementTypes;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.util.HashSet;
import java.util.Set;

/**
 * Colours type names. A token-class highlighter cannot: the lexer knows an
 * identifier from a keyword, not a type from a variable, so without this every
 * type in the tree reads as ordinary text.
 *
 * <p>Only evidence counts. An identifier is a type when the parse tree says so -
 * it sits in a TYPE_EXPR and is not the name of a parameter or field there - or
 * when it is the name a {@code type} or {@code enum} declaration introduces, or
 * when it is the selected name of an imported package followed by a brace
 * ({@code bytes.Buffer{...}}). Nothing is coloured because its text matches a
 * declared name: that rule was tried, and one mis-parse upstream put a variable
 * name into the declared set, after which every use of that variable turned into
 * a false positive. Type position is evidence; a matching string is not.
 */
public final class MoxieTypeAnnotator implements Annotator, com.intellij.openapi.project.DumbAware {
    public static final TextAttributesKey TYPE_NAME =
            TextAttributesKey.createTextAttributesKey("MOXIE_TYPE_NAME", DefaultLanguageHighlighterColors.CLASS_NAME);

    private static final Key<CachedValue<Set<String>>> PACKAGES = Key.create("moxie.importedPackages");
    private static final Key<CachedValue<Set<String>>> TYPES = Key.create("moxie.declaredTypes");
    private static final Key<CachedValue<Set<String>>> FUNCS = Key.create("moxie.declaredFuncs");
    private static final Key<CachedValue<Set<String>>> BINDINGS = Key.create("moxie.packageBindings");
    private static final Key<CachedValue<java.util.Map<String, Integer>>> SCOPED_NAMES =
            Key.create("moxie.scopedNames");
    private static final Key<CachedValue<CharSequence>> FILE_TEXT = Key.create("moxie.fileText");
    private static final Key<CachedValue<String>> PACKAGE_DIR = Key.create("moxie.packageDir");

    /** The file's characters, cached: asking the document manager per token is not free. */
    private static CharSequence textOf(PsiFile file) {
        return CachedValuesManager.getCachedValue(file, FILE_TEXT, () -> {
            com.intellij.openapi.editor.Document doc =
                    PsiDocumentManager.getInstance(file.getProject()).getDocument(file);
            CharSequence text = doc != null ? doc.getCharsSequence() : file.getText();
            return CachedValueProvider.Result.create(text, file);
        });
    }

    /**
     * True when the text before the offset is inside a comment.
     *
     * <p>A comment mentioning a name looks like a use of it: the doc line above
     * an interface method names `json.Unmarshaler`, and the annotator was
     * colouring that word inside the comment while the method's own name stayed
     * plain. The lexer decides what a comment covers; this asks the text, because
     * a name the annotator can see as an identifier is a name a comment already
     * ended before, and only the text knows where.
     */
    private static boolean inComment(PsiFile file, int offset) {
        CharSequence doc = textOf(file);
        if (doc == null) return false;
        int lineStart = offset;
        while (lineStart > 0 && doc.charAt(lineStart - 1) != '\n') lineStart--;
        boolean string = false;
        boolean block = false;
        for (int i = lineStart; i + 1 < offset; i++) {
            char c = doc.charAt(i);
            char n = doc.charAt(i + 1);
            if (block) {
                if (c == '*' && n == '/') {
                    block = false;
                    i++;
                }
                continue;
            }
            if (string) {
                if (c == '\\') {
                    i++;
                } else if (c == '"') {
                    string = false;
                }
                continue;
            }
            if (c == '"') {
                string = true;
            } else if (c == '/' && n == '/') {
                return true;
            }
        }
        // A block comment that opened on an earlier line and has not closed.
        int from = 0;
        while (from + 1 < offset) {
            int open = -1;
            for (int i = from; i + 1 < offset; i++) {
                if (doc.charAt(i) == '/' && doc.charAt(i + 1) == '*') {
                    open = i;
                    break;
                }
            }
            if (open < 0) break;
            int close = -1;
            for (int i = open + 2; i + 1 < offset; i++) {
                if (doc.charAt(i) == '*' && doc.charAt(i + 1) == '/') {
                    close = i;
                    break;
                }
            }
            if (close < 0) return true;
            from = close + 2;
        }
        return false;
    }

    /** The directory that is the file's package, cached per file. */
    private static String dirOf(PsiFile file) {
        return CachedValuesManager.getCachedValue(file, PACKAGE_DIR, () ->
                CachedValueProvider.Result.create(
                        file.getVirtualFile() == null ? null
                                : file.getVirtualFile().getParent() == null ? null
                                : file.getVirtualFile().getParent().getPath(), file));
    }

    /** One resolver per project: it holds no per-element state. */
    private static final java.util.Map<com.intellij.openapi.project.Project, dev.moxie.ij.index.MoxieResolver>
            RESOLVERS = new java.util.concurrent.ConcurrentHashMap<>();

    private static boolean NOIDX_LOGGED = false;

    @Override
    public void annotate(@NotNull PsiElement element, @NotNull AnnotationHolder holder) {
        if (element.getNode() == null) {
            return;
        }
        if (element.getNode().getElementType() == MoxieElementTypes.RESULT) {
            checkNamedResult(element, holder);
            return;
        }
        if (!isIdentifier(element)) {
            return;
        }
        PsiFile file = element.getContainingFile();
        if (file == null) {
            return;
        }
        Model model = colours(file);
        int offset = element.getTextRange().getStartOffset();
        TextAttributesKey key = model.colours.get(offset);
        if (key == null) {
            // Decided live: a cached answer outlived the index that should have changed
            // it, so a name stayed squiggled after the package it belongs to was scanned.
            if (isUndefined(element)) {
                holder.newAnnotation(HighlightSeverity.ERROR,
                                "undefined: " + element.getText())
                        .range(element.getTextRange())
                        .create();
            }
            return;
        }
        holder.newSilentAnnotation(HighlightSeverity.INFORMATION)
                .range(element.getTextRange())
                .textAttributes(key)
                .create();
    }

    private static final Key<CachedValue<Model>> COLOURS = Key.create("moxie.colours");

    /** The colours of a file. Undefined names are decided live, not cached. */
    private static final class Model {
        final java.util.Map<Integer, TextAttributesKey> colours = new java.util.HashMap<>();
    }

    /**
     * Every colour in the file, computed once per PSI change.
     *
     * <p>The rules decide one identifier at a time, so running them from the annotator
     * means the whole chain executes for every leaf on every pass, and the daemon re-runs
     * a pass on every keystroke. One walk fills a map and the annotator turns a lookup
     * into an annotation; the map is dropped when the file's PSI changes.
     */
    private static Model colours(PsiFile file) {
        return CachedValuesManager.getCachedValue(file, COLOURS, () ->
                CachedValueProvider.Result.create(buildColours(file), file,
                        dev.moxie.ij.index.MoxieSourceIndex.TRACKER));
    }

    private static Model buildColours(PsiFile file) {
        Model model = new Model();
        for (PsiElement element : PsiTreeUtil.findChildrenOfType(file, PsiElement.class)) {
            if (element.getNode() == null || !isIdentifier(element)) {
                continue;
            }
            int offset = element.getTextRange().getStartOffset();
            TextAttributesKey key = decide(element);
            if (key != null) {
                model.colours.put(offset, key);
            }
        }
        return model;
    }

    /**
     * True for a name nothing defines.
     *
     * <p>Deliberately narrow: a name after a dot is a member of something whose type may
     * live in another package, a key or label ends in a colon, a declaration is not a use,
     * and anything the package index knows is defined by definition. What is left is a bare
     * name - a call, a variable, a type - that is in no scope and in no package, which is
     * the error a compiler reports.
     */
    private static boolean isUndefined(PsiElement element) {
        String text = element.getText();
        if (text.isEmpty() || MoxieSyntaxHighlighter.isBuiltin(text)) {
            return false;
        }
        PsiFile file = element.getContainingFile();
        if (file == null) {
            return false;
        }
        if (element.getParent() != null && element.getParent().getNode() != null
                && element.getParent().getNode().getElementType() == MoxieElementTypes.NAME_DECL) {
            return false;
        }
        // Only a CALLED name is judged. A parameter inside a func type, a field, a label
        // and a bare reference are all shapes this tree parses without a declaration node
        // to hang them on, and a check that guesses at them produces squiggles on names
        // that are defined. A call to a name nothing defines is the case that matters and
        // the one that can be decided without a parse the plugin does not have.
        if (!isCall(element)) {
            return false;
        }
        for (PsiElement up = element.getParent(); up != null; up = up.getParent()) {
            if (up.getNode() == null) {
                break;
            }
            if (up.getNode().getElementType() == MoxieElementTypes.TYPE_EXPR) {
                return false;
            }
        }
        PsiElement prev = element.getPrevSibling();
        while (prev != null && prev.getText().isBlank()) {
            prev = prev.getPrevSibling();
        }
        if (prev != null && ".".equals(prev.getText())) {
            return false;
        }
        CharSequence document = textOf(file);
        if (document == null) {
            return false;
        }
        int after = element.getTextRange().getEndOffset();
        while (after < document.length() && Character.isWhitespace(document.charAt(after))) {
            after++;
        }
        if (after < document.length() && document.charAt(after) == ':') {
            return false;
        }
        if (isScopedReference(element, text) || isParameter(element)) {
            return false;
        }
        dev.moxie.ij.index.MoxieSourceIndex idx =
                dev.moxie.ij.index.MoxieSourceIndex.getInstance(file.getProject());
        if (idx == null) {
            return false;
        }
        if (idx.decls(dirOf(file)).isEmpty()) {
            // The package has not been scanned yet: every name in it would look undefined,
            // which is exactly the storm this check caused on first open.
            return false;
        }
        if (idx.find(dirOf(file), text) != null) {
            return false;
        }
        return new dev.moxie.ij.index.MoxieResolver(idx).resolve(element) == null;
    }

    /** The colour an identifier takes, or null for plain. */
    private static TextAttributesKey decide(@NotNull PsiElement element) {
        if (element.getNode() == null || !isIdentifier(element)) {
            return null;
        }
        PsiFile file = element.getContainingFile();
        if (file == null) {
            return null;
        }
        String text = element.getText();
        if (text.isEmpty() || MoxieSyntaxHighlighter.isBuiltin(text)) {
            return null;
        }
        if (inComment(file, element.getTextRange().getStartOffset())) {
            return null;
        }
        // A type reached through a package qualifier is gold before anything else looks at
        // it: `fmt.Stringer` sits in a type expression like its unqualified neighbour, and
        // the guards below are written for field and key positions.
        if (isQualifiedType(element)) {
            return TYPE_NAME;
        }
        // A member of an enum block is a package constant: plain, and never a type even
        // when its name matches one.
        for (PsiElement up = element.getParent(); up != null; up = up.getParent()) {
            if (up.getNode() == null) {
                break;
            }
            IElementType t = up.getNode().getElementType();
            if (t == MoxieElementTypes.ENUM_DECL) {
                return null;
            }
            if (t == MoxieElementTypes.FUNC_DECL || t == MoxieElementTypes.BLOCK) {
                break;
            }
        }
        // A declaration's own name is never a use, and it is decided before the
        // call rule: an interface method's name is followed by its parameter list,
        // so `Unmarshal(b []byte)` was read as a call to a package function named
        // Unmarshal while its neighbours stayed plain. A field's own name is plain
        // for the same reason - without this, `F` in `F, E, W, I, D, T LevelPrinter`
        // resolved to the TYPE `F` and drew as a type while the five names beside it
        // stayed plain.
        PsiElement owner = element.getParent();
        if (owner != null && owner.getNode() != null
                && owner.getNode().getElementType() == MoxieElementTypes.NAME_DECL
                && owner.getParent() != null && owner.getParent().getNode() != null) {
            IElementType ownerType = owner.getParent().getNode().getElementType();
            if (ownerType == MoxieElementTypes.FIELD) {
                return null;
            }
            // A method declared with a receiver is a real function and keeps its
            // colour; this is about names that introduce storage or a signature.
            if (ownerType == MoxieElementTypes.FUNC_DECL) {
                return MoxieSyntaxHighlighter.FUNCTION;
            }
        }
        // A called name is a function whatever the receiver's type is: `t.Error(` is a
        // method of a parameter whose type lives in another package, and no field table
        // covers it.
        if (isCall(element)) {
            return MoxieSyntaxHighlighter.FUNCTION;
        }
        // A key in a composite literal (`F: l.F.Chk`) or a label is a name, not a
        // function or a type: the colon decides it, before any other rule. The
        // character after the name is read from the document, because the colon is
        // not reliably a PSI sibling of the name inside a statement.
        CharSequence document = textOf(file);
        if (document == null) {
            return null;
        }
        int after = element.getTextRange().getEndOffset();
        while (after < document.length() && Character.isWhitespace(document.charAt(after))) {
            after++;
        }
        if (after < document.length() && document.charAt(after) == ':') {
            // A key in a composite literal is plain unless its FIELD's type is a
            // function: `c = &Check{F: l.F.Chk}` names Check.F, and Check.F is a
            // field of function type, so the key takes the function colour.
            dev.moxie.ij.index.MoxieSourceIndex idx =
                    dev.moxie.ij.index.MoxieSourceIndex.getInstance(file.getProject());
            if (idx != null) {
                idx.decls(dirOf(file));
                String literalType = literalTypeAt(document, element.getTextRange().getStartOffset());
                if (idx.isFuncType(idx.fieldType(literalType, text))) {
                    return MoxieSyntaxHighlighter.FUNCTION;
                }
            }
            return null;
        }
        // A resolved name is coloured by what it declares, which is the only rule
        // that can tell a type from a function from a binding in another package.
        dev.moxie.ij.index.MoxieSourceIndex idx0 =
                dev.moxie.ij.index.MoxieSourceIndex.getInstance(file.getProject());
        dev.moxie.ij.index.MoxieResolver resolver = idx0 == null ? null
                : RESOLVERS.computeIfAbsent(file.getProject(),
                        p -> new dev.moxie.ij.index.MoxieResolver(idx0));
        dev.moxie.ij.index.MoxieDecl decl = resolver == null ? null : resolver.resolve(element);
        if (decl != null) {
            switch (decl.kind) {
                case TYPE:
                    return TYPE_NAME;
                case FUNC:
                    return MoxieSyntaxHighlighter.FUNCTION;
                case BINDING:
                    // A binding whose value is a function (`msgCol = fmt.Sprint`) is a
                    // function at its call sites.
                    if (isCall(element)) {
                        return MoxieSyntaxHighlighter.FUNCTION;
                    }
                    // Otherwise plain, like a Go package variable. The colour that
                    // marks a constant belongs to a `const` declaration, not to every
                    // package-level name: `id = "id"` reads as a var.
                    return null;
            }
        }
        // A qualifier is a name, never a type: `time` in `time.Time` sits inside a
        // TYPE_EXPR like its neighbour, and the type-position rule was painting it
        // gold. The name before a dot is always the qualifier.
        PsiElement qualifierNext = nextSignificant(element);
        if (qualifierNext != null && qualifierNext.getNode() != null
                && ".".equals(qualifierNext.getText())) {
            // A name before a dot is a qualifier - unless the function's own
            // signature declared it. `en.Marshal(dst)` is the receiver being used,
            // and `time.Time` is a package; the scope tells them apart, the dot
            // does not.
            if (isScopedReference(element, text)) {
                return MoxieSyntaxHighlighter.PARAMETER;
            }
            return null;
        }
        if (inTypePosition(element) || declaredName(element)
                || qualifiedLiteralType(element, file) || localLiteralType(element, file, text)) {
            return TYPE_NAME;
        }
        if (isPackageQualifier(element, file)) {
            // A package name is plain: it is a name like any other global, and the Go
            // scheme's choice to draw it as a type is not a reason to.
            return null;
        }
        if (isPackageBinding(element, file)) {
            // The declaration of a package-level name the resolver did not resolve:
            // the constant colour only when the declaration says `const`.
            if (declaredConst(element)) {
                return MoxieSyntaxHighlighter.CONSTANT;
            }
            return null;
        }
        if (isScopedReference(element, text)) {
            return MoxieSyntaxHighlighter.PARAMETER;
        }
        if (isParameter(element)) {
            // The signature's names take the scheme's parameter colour. CONSTANT
            // was the old choice and it is not in every scheme: Material Oceanic
            // leaves it undefined, so the fallback ended at TEXT and a parameter
            // looked like any other name.
            return MoxieSyntaxHighlighter.PARAMETER;
        }
        if (isFunction(element, file)) {
            // A call or a reference to a function takes the builtin colour,
            // upright: the scheme's predefined-symbol attribute is italic, which
            // suits a type keyword and not every call in a file.
            return MoxieSyntaxHighlighter.FUNCTION;
        }
        return null;
        }


    /**
     * True for a call or a reference to a function: a name followed by `(`, a
     * selector's member (`L.F.Chk`, `fmt.Sprint`), or a name this file declares as
     * a function and uses elsewhere (`GetPrinter`).
     */
    /**
     * The type named before the brace that opens the literal this offset sits in:
     * for `c = &Check{F: ...}` and an offset at `F`, that is `Check`.
     */
    private static @Nullable String literalTypeAt(CharSequence document, int offset) {
        int depth = 0;
        int i = Math.min(offset, document.length()) - 1;
        while (i >= 0) {
            char c = document.charAt(i);
            if (c == '}') {
                depth++;
            } else if (c == '{') {
                if (depth == 0) {
                    int k = i - 1;
                    while (k >= 0 && (Character.isWhitespace(document.charAt(k)) || document.charAt(k) == '&')) {
                        k--;
                    }
                    int end = k + 1;
                    while (k >= 0 && (Character.isLetterOrDigit(document.charAt(k))
                            || document.charAt(k) == '_' || document.charAt(k) == '.')) {
                        k--;
                    }
                    if (end > k + 1) {
                        return document.subSequence(k + 1, end).toString();
                    }
                    return null;
                }
                depth--;
            }
            i--;
        }
        return null;
    }

    /** True for an imported package used as a qualifier: `fmt` in `fmt.X`. */
    private static boolean isPackageQualifier(PsiElement element, PsiFile file) {
        PsiElement next = nextSignificant(element);
        if (next == null || next.getNode() == null || !".".equals(next.getText())) {
            return false;
        }
        return importedPackages(file).contains(element.getText());
    }

    private static boolean isFunction(PsiElement element, PsiFile file) {
        // The compiler answers this for every name - member, local, field or package
        // function - so it decides first. The resolver below stays as the fallback for the
        // moment before the symbol map for this file arrives.
        dev.moxie.ij.tool.MoxieSymbols.Sym sym = dev.moxie.ij.tool.MoxieSymbols.at(
                file, element.getTextRange().getStartOffset(), element.getText());
        if (sym != null) {
            return sym.isFunction();
        }
        // A member of a VALUE's selector (`l.F.Chk`) is a field until a type
        // checker says otherwise, and `F` is a struct field in that file, not a
        // function. Only a called name, or a name this package declares as a
        // function, is coloured here; a member of a package qualifier
        // (`fmt.Sprint`) is decided by the resolver.
        // A member of a value's selector is a function when the FIELD's type is a
        // function: in `l.F.Chk` the field `F` has a struct type and stays plain,
        // while `Chk` names a field whose type is the function type `Chk`.
        if (isSelectorMember(element)) {
            dev.moxie.ij.index.MoxieSourceIndex idx =
                    dev.moxie.ij.index.MoxieSourceIndex.getInstance(file.getProject());
            if (idx == null) {
                return false;
            }
            // The struct tables are filled by scanning the file's own package.
            String dir = dirOf(file);
            idx.decls(dir);
            String mt = new dev.moxie.ij.index.MoxieResolver(idx).memberType(element);
            return idx.isFuncType(mt);
        }
        return isCall(element) || declaredFunctions(file).contains(element.getText());
    }

    /** True when the name is the member of a selector: the dot is to its left. */
    private static boolean isSelectorMember(PsiElement element) {
        PsiElement prev = prevSignificant(element);
        return prev != null && prev.getNode() != null
                && ".".equals(prev.getText());
    }

    /** Names this file declares with `func`, methods included. */
    private static Set<String> declaredFunctions(PsiFile file) {
        return CachedValuesManager.getCachedValue(file, FUNCS, () -> {
            Set<String> names = new HashSet<>();
            for (PsiElement decl : PsiTreeUtil.findChildrenOfType(file, PsiElement.class)) {
                if (decl.getNode() == null
                        || decl.getNode().getElementType() != MoxieElementTypes.FUNC_DECL) {
                    continue;
                }
                PsiElement child = decl.getFirstChild();
                while (child != null) {
                    if (child.getNode() != null
                            && child.getNode().getElementType() == MoxieElementTypes.NAME_DECL) {
                        names.add(child.getText());
                        break;
                    }
                    child = child.getNextSibling();
                }
            }
            return CachedValueProvider.Result.create(names, file);
        });
    }

    /** True for a name that is being called: `f(`, `L.F.Chk(`. */
    private static boolean isCall(PsiElement element) {
        if (element.getNode() == null
                || element.getNode().getElementType() == MoxieElementTypes.NAME_DECL) {
            return false;
        }
        PsiElement next = nextSignificant(element);
        return next != null && next.getNode() != null
                && next.getNode().getElementType() == MoxieTokens.LPAREN;
    }

    /**
     * True when the name is declared in the enclosing function - a parameter, a named
     * result, or a local - and this occurrence is a use of it. The declaration site is
     * covered by isParameter; this is the body, where a parameter is still scoped.
     */
    /**
     * A function's own result must be named: `(err error)`, not `(error)`. A func TYPE
     * may leave results unnamed, so the check stops at TYPE_EXPR and FUNC_LIT.
     */
    private static void checkNamedResult(PsiElement result, AnnotationHolder holder) {
        for (PsiElement c = result.getFirstChild(); c != null; c = c.getNextSibling()) {
            if (c.getNode() != null && c.getNode().getElementType() == MoxieElementTypes.NAME_DECL) {
                return;
            }
        }
        for (PsiElement p = result.getParent(); p != null; p = p.getParent()) {
            if (p.getNode() == null) {
                return;
            }
            IElementType t = p.getNode().getElementType();
            if (t == MoxieElementTypes.TYPE_EXPR || t == MoxieElementTypes.FUNC_LIT) {
                return;
            }
            if (t == MoxieElementTypes.FUNC_DECL) {
                holder.newAnnotation(HighlightSeverity.ERROR,
                                "a return value must be named: `(err error)`, not `(error)`")
                        .range(result.getTextRange())
                        .create();
                return;
            }
        }
    }

    private static boolean isScopedReference(PsiElement element, String name) {
        PsiElement func = element.getParent();
        while (func != null && (func.getNode() == null
                || (func.getNode().getElementType() != MoxieElementTypes.FUNC_DECL
                && func.getNode().getElementType() != MoxieElementTypes.FUNC_LIT))) {
            func = func.getParent();
        }
        if (func == null) {
            return false;
        }
        Integer declared = scopedNames(func).get(name);
        return declared != null && declared <= element.getTextRange().getStartOffset();
    }

    /**
     * Every name the function's SIGNATURE declares - parameters and named results - mapped
     * to where its declaration starts. Locals are deliberately absent: they are plain names,
     * not parameters. Cached on the function, because walking its whole subtree for every
     * identifier made the annotator quadratic in the size of a body.
     */
    private static java.util.Map<String, Integer> scopedNames(PsiElement func) {
        return CachedValuesManager.getCachedValue(func, SCOPED_NAMES, () -> {
            java.util.Map<String, Integer> names = new java.util.HashMap<>();
            for (PsiElement d : PsiTreeUtil.findChildrenOfType(func, PsiElement.class)) {
                if (d.getNode() == null || d.getNode().getElementType() != MoxieElementTypes.NAME_DECL) {
                    continue;
                }
                boolean scoped = false;
                for (PsiElement p = d.getParent(); p != null && !p.equals(func); p = p.getParent()) {
                    if (p.getNode() == null) {
                        break;
                    }
                    IElementType t = p.getNode().getElementType();
                    // Only a parameter or a named result takes the parameter
                    // colour. A local is a local: colouring `var start int32` the
                    // same as the signature's names said the body's own variables
                    // were part of the signature.
                    if (t == MoxieElementTypes.PARAM || t == MoxieElementTypes.RESULT
                            || t == MoxieElementTypes.RECEIVER) {
                        scoped = true;
                        break;
                    }
                }
                if (scoped) {
                    names.putIfAbsent(d.getText(), d.getTextRange().getStartOffset());
                }
            }
            return CachedValueProvider.Result.create(names, func);
        });
    }

    /** True for a parameter's name: it sits inside a PARAM, RESULT or RECEIVER node. */
    private static boolean isParameter(PsiElement element) {
        // The annotator is handed the leaf token, never the NAME_DECL node, so the
        // declaration has to be found above it: leaf -> NAME_DECL -> PARAM or RESULT.
        PsiElement decl = element.getParent();
        if (decl == null || decl.getNode() == null
                || decl.getNode().getElementType() != MoxieElementTypes.NAME_DECL) {
            return false;
        }
        for (PsiElement p = decl.getParent(); p != null; p = p.getParent()) {
            if (p.getNode() == null) return false;
            IElementType t = p.getNode().getElementType();
            // A receiver is a parameter: same node shape, same scoping, same colour. It was the
            // one name in a signature that fell through to the plain-identifier branch.
            if (t == MoxieElementTypes.PARAM || t == MoxieElementTypes.RESULT
                    || t == MoxieElementTypes.RECEIVER) return true;
            if (t == MoxieElementTypes.FUNC_DECL || t == MoxieElementTypes.FUNC_LIT
                    || t == MoxieElementTypes.BLOCK) return false;
        }
        return false;
    }

    /** True when the SPEC holding this name sits under a `const` declaration. */
    private static boolean declaredConst(PsiElement element) {
        for (PsiElement p = element; p != null; p = p.getParent()) {
            if (p.getNode() == null) return false;
            IElementType t = p.getNode().getElementType();
            if (t == MoxieElementTypes.CONST_DECL) return true;
            if (t == MoxieElementTypes.VAR_DECL) return false;
            if (p instanceof PsiFile) return false;
        }
        return false;
    }

    /** True for a package-scope binding: `Names = ...`, `ErrUnsupported error`. */
    private static boolean isPackageBinding(PsiElement element, PsiFile file) {
        return packageBindings(file).contains(element.getText());
    }

    private static Set<String> packageBindings(PsiFile file) {
        return CachedValuesManager.getCachedValue(file, BINDINGS, () -> {
            Set<String> names = new HashSet<>();
            for (PsiElement decl : PsiTreeUtil.findChildrenOfType(file, PsiElement.class)) {
                if (decl.getNode() == null) continue;
                if (decl.getNode().getElementType() != MoxieElementTypes.VALUE_SPEC) continue;
                // File scope only: a `var x` inside a body is a local, and Moxie's
                // immutability rule is about the package, not the frame.
                boolean local = false;
                for (PsiElement up = decl.getParent(); up != null; up = up.getParent()) {
                    if (up.getNode() == null) break;
                    IElementType t = up.getNode().getElementType();
                    if (t == MoxieElementTypes.BLOCK || t == MoxieElementTypes.FUNC_DECL
                            || t == MoxieElementTypes.FUNC_LIT) {
                        local = true;
                        break;
                    }
                    if (up instanceof PsiFile) break;
                }
                if (local) continue;
                PsiElement child = decl.getFirstChild();
                while (child != null) {
                    if (child.getNode() != null
                            && child.getNode().getElementType() == MoxieElementTypes.NAME_DECL) {
                        names.add(child.getText());
                        break;
                    }
                    child = child.getNextSibling();
                }
            }
            return CachedValueProvider.Result.create(names, file);
        });
    }

    private static boolean isIdentifier(PsiElement element) {
        IElementType type = element.getNode().getElementType();
        if (!(type instanceof MoxieTokenType)) {
            return false;
        }
        return ((MoxieTokenType) type).highlight() == MoxieTokenType.Highlight.IDENTIFIER;
    }

    /**
     * True when the identifier sits in a type expression and is not the name of
     * a parameter or field there. The NAME_DECL check is what keeps
     * `func(w io.Writer)` and `(n int64)` from colouring `w` and `n`.
     */
    /**
     * True when the identifier is a direct child of a TYPE_EXPR.
     *
     * <p>Deliberately the parent, not an ancestor: a parameter, result or field
     * name sits under NAME_DECL inside PARAM/RESULT/FIELD, and walking up to
     * "anything inside a type" colours those names because the enclosing
     * declaration contains a type too. A type reference's own identifier is a
     * direct child of the TYPE_EXPR the parser wraps around it, at every nesting
     * level - `[]io.Reader`, `*T`, `map[string]T` each get their own.
     */
    private static boolean inTypePosition(PsiElement element) {
        PsiElement parent = element.getParent();
        return parent != null && parent.getNode() != null
                && parent.getNode().getElementType() == MoxieElementTypes.TYPE_EXPR;
    }

    /** The name a `type` or `enum` declaration introduces. */
    private static boolean declaredName(PsiElement element) {
        PsiElement decl = element.getParent();
        if (decl == null || decl.getNode() == null
                || decl.getNode().getElementType() != MoxieElementTypes.NAME_DECL) {
            return false;
        }
        // The name sits in a TYPE_SPEC (ENUM_SPEC) inside the declaration, not
        // directly under it: `type headerError struct{...}` is TYPE_DECL ->
        // TYPE_SPEC -> NAME_DECL. Looking only at the parent coloured every
        // reference and none of the declarations.
        PsiElement owner = decl.getParent();
        for (int i = 0; i < 3 && owner != null; i++) {
            if (owner.getNode() == null) {
                return false;
            }
            IElementType type = owner.getNode().getElementType();
            if (type == MoxieElementTypes.TYPE_DECL || type == MoxieElementTypes.ENUM_DECL) {
                return true;
            }
            owner = owner.getParent();
        }
        return false;
    }

    /**
     * `pkg.Type{...}`: the qualifier is an imported package and a brace follows
     * the selected name, which is a composite literal, so the selected name is a
     * type. The qualifier keeps the identifier colour - it is a package.
     */
    private static boolean qualifiedLiteralType(PsiElement element, PsiFile file) {
        PsiElement dot = nextSignificant(element);
        if (dot == null || !".".equals(dot.getText())) {
            return false;
        }
        PsiElement qualifier = prevSignificant(element);
        if (qualifier == null || !isIdentifier(qualifier)) {
            return false;
        }
        if (!importedPackages(file).contains(qualifier.getText())) {
            return false;
        }
        return braceFollows(dot.getNextSibling());
    }

    private static boolean braceFollows(@Nullable PsiElement element) {
        PsiElement e = element;
        for (int i = 0; i < 6 && e != null; i++) {
            if (isTrivial(e)) {
                e = e.getNextSibling();
                continue;
            }
            String text = e.getText();
            if ("{".equals(text)) {
                return true;
            }
            if (!isIdentifier(e) && !".".equals(text)
                    && !"[".equals(text) && !"]".equals(text) && !"*".equals(text)) {
                return false;
            }
            e = e.getNextSibling();
        }
        return false;
    }

    /**
     * Whitespace and comments are siblings in the PSI. Skipping them is what
     * makes `headerError{...}` recognisable: between the name and the brace the
     * tree holds whitespace leaves, and a sibling walk that does not step over
     * them decides the literal is not a literal.
     */
    private static boolean isTrivial(PsiElement element) {
        if (element.getNode() == null) {
            return true;
        }
        IElementType type = element.getNode().getElementType();
        if (type == com.intellij.psi.TokenType.WHITE_SPACE
                || type == com.intellij.psi.TokenType.NEW_LINE_INDENT) {
            return true;
        }
        return dev.moxie.ij.lexer.MoxieTokens.COMMENTS.contains(type);
    }

    private static PsiElement nextSignificant(PsiElement element) {
        PsiElement e = element == null ? null : element.getNextSibling();
        while (e != null && isTrivial(e)) {
            e = e.getNextSibling();
        }
        return e;
    }

    private static PsiElement prevSignificant(PsiElement element) {
        PsiElement e = element == null ? null : element.getPrevSibling();
        while (e != null && isTrivial(e)) {
            e = e.getPrevSibling();
        }
        return e;
    }

    /**
     * A type this file declares, used as a composite literal's element type:
     * the name is a declared type and the next non-trivial tokens are the brace.
     */
    private static boolean localLiteralType(PsiElement element, PsiFile file, String text) {
        return declaredTypes(file).contains(text) && braceFollows(element.getNextSibling());
    }

    private static Set<String> declaredTypes(PsiFile file) {
        return CachedValuesManager.getCachedValue(file, TYPES, () -> {
            Set<String> names = new HashSet<>();
            collect(file, MoxieElementTypes.TYPE_DECL, names);
            collect(file, MoxieElementTypes.ENUM_DECL, names);
            return CachedValueProvider.Result.create(names, file);
        });
    }

    private static void collect(PsiFile file, IElementType kind, Set<String> into) {
        for (PsiElement decl : PsiTreeUtil.findChildrenOfType(file, PsiElement.class)) {
            if (decl.getNode() == null || decl.getNode().getElementType() != kind) {
                continue;
            }
            PsiElement child = decl.getFirstChild();
            while (child != null) {
                if (child.getNode() != null
                        && child.getNode().getElementType() == MoxieElementTypes.NAME_DECL) {
                    into.add(child.getText());
                    break;
                }
                child = child.getNextSibling();
            }
        }
    }

    private static Set<String> importedPackages(PsiFile file) {
        return CachedValuesManager.getCachedValue(file, PACKAGES, () -> {
            Set<String> names = new HashSet<>();
            for (PsiElement spec : PsiTreeUtil.findChildrenOfType(file, PsiElement.class)) {
                if (spec.getNode() == null
                        || spec.getNode().getElementType() != MoxieElementTypes.IMPORT_SPEC) {
                    continue;
                }
                for (PsiElement leaf : PsiTreeUtil.findChildrenOfType(spec, PsiElement.class)) {
                    if (isIdentifier(leaf)) {
                        names.add(leaf.getText());
                    }
                }
            }
            return CachedValueProvider.Result.create(names, file);
        });
    }
    /** True for a `.Name` whose qualifier package declares a type called Name. */
    /** True for the package part of a qualified type: `text` in `text.Scanner`. */
    private static boolean isTypeQualifier(PsiElement element) {
        PsiElement dot = element.getNextSibling();
        while (dot != null && dot.getText().isBlank()) {
            dot = dot.getNextSibling();
        }
        if (dot == null || !".".equals(dot.getText())) {
            return false;
        }
        PsiElement member = dot.getNextSibling();
        while (member != null && member.getText().isBlank()) {
            member = member.getNextSibling();
        }
        if (member == null || member.getNode() == null || !isIdentifier(member)) {
            return false;
        }
        PsiFile file = element.getContainingFile();
        if (file == null) {
            return false;
        }
        dev.moxie.ij.index.MoxieSourceIndex idx =
                dev.moxie.ij.index.MoxieSourceIndex.getInstance(file.getProject());
        if (idx == null) {
            return false;
        }
        dev.moxie.ij.index.MoxieResolver resolver =
                RESOLVERS.computeIfAbsent(file.getProject(),
                        p -> new dev.moxie.ij.index.MoxieResolver(idx));
        dev.moxie.ij.index.MoxieDecl decl = resolver.resolve(member);
        // Go colours the qualifier of a type reference like the type itself; a
        // qualifier of a function or a field stays plain.
        return decl != null && decl.kind == dev.moxie.ij.index.MoxieDecl.Kind.TYPE;
    }

    private static boolean isQualifiedType(PsiElement element) {
        PsiElement prev = element.getPrevSibling();
        while (prev != null && prev.getText().isBlank()) {
            prev = prev.getPrevSibling();
        }
        if (prev == null || !".".equals(prev.getText())) {
            return false;
        }
        PsiFile file = element.getContainingFile();
        if (file == null) {
            return false;
        }
        dev.moxie.ij.index.MoxieSourceIndex idx =
                dev.moxie.ij.index.MoxieSourceIndex.getInstance(file.getProject());
        if (idx == null) {
            return false;
        }
        dev.moxie.ij.index.MoxieResolver resolver =
                RESOLVERS.computeIfAbsent(file.getProject(),
                        p -> new dev.moxie.ij.index.MoxieResolver(idx));
        dev.moxie.ij.index.MoxieDecl decl = resolver.resolve(element);
        return decl != null && decl.kind == dev.moxie.ij.index.MoxieDecl.Kind.TYPE;
    }
}
