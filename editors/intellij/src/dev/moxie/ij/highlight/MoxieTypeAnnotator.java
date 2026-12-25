package dev.moxie.ij.highlight;

import com.intellij.lang.annotation.AnnotationHolder;
import com.intellij.lang.annotation.Annotator;
import com.intellij.lang.annotation.HighlightSeverity;
import com.intellij.openapi.editor.DefaultLanguageHighlighterColors;
import com.intellij.openapi.editor.colors.TextAttributesKey;
import com.intellij.openapi.util.Key;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.tree.IElementType;
import com.intellij.psi.util.CachedValue;
import com.intellij.psi.util.CachedValueProvider;
import com.intellij.psi.util.CachedValuesManager;
import com.intellij.psi.util.PsiTreeUtil;
import dev.moxie.ij.lexer.MoxieTokenType;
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
public final class MoxieTypeAnnotator implements Annotator {
    public static final TextAttributesKey TYPE_NAME =
            TextAttributesKey.createTextAttributesKey("MOXIE_TYPE_NAME", DefaultLanguageHighlighterColors.CLASS_NAME);

    private static final Key<CachedValue<Set<String>>> PACKAGES = Key.create("moxie.importedPackages");
    private static final Key<CachedValue<Set<String>>> TYPES = Key.create("moxie.declaredTypes");

    @Override
    public void annotate(@NotNull PsiElement element, @NotNull AnnotationHolder holder) {
        if (element.getNode() == null || !isIdentifier(element)) {
            return;
        }
        PsiFile file = element.getContainingFile();
        if (file == null) {
            return;
        }
        String text = element.getText();
        if (text.isEmpty() || MoxieSyntaxHighlighter.isBuiltin(text)) {
            return;
        }
        if (inTypePosition(element) || declaredName(element) || qualifiedLiteralType(element, file)
                || localLiteralType(element, file, text)) {
            holder.newSilentAnnotation(HighlightSeverity.INFORMATION)
                    .range(element.getTextRange())
                    .textAttributes(TYPE_NAME)
                    .create();
        }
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
    private static boolean inTypePosition(PsiElement element) {
        PsiElement up = element.getParent();
        while (up != null) {
            IElementType type = up.getNode() == null ? null : up.getNode().getElementType();
            if (type == MoxieElementTypes.NAME_DECL) {
                return false;
            }
            if (type == MoxieElementTypes.TYPE_EXPR) {
                return true;
            }
            // The receiver's name is never wrapped in NAME_DECL (the parser
            // skips the group), and a parameter, result or field name is the
            // first identifier in its slot whatever the tree says. An identifier
            // that leads a declaration slot is a name; the ones after it are
            // types.
            if (type == MoxieElementTypes.RECEIVER || type == MoxieElementTypes.PARAM
                    || type == MoxieElementTypes.RESULT || type == MoxieElementTypes.FIELD) {
                return !leadsDeclarationSlot(element, up);
            }
            if (type == MoxieElementTypes.BLOCK || type == MoxieElementTypes.FUNC_DECL) {
                return false;
            }
            up = up.getParent();
        }
        return false;
    }

    /** True when this identifier is the first leaf of the declaration slot. */
    private static boolean leadsDeclarationSlot(PsiElement element, PsiElement slot) {
        PsiElement leaf = PsiTreeUtil.getDeepestFirst(slot);
        return leaf == element;
    }

    /** The name a `type` or `enum` declaration introduces. */
    private static boolean declaredName(PsiElement element) {
        PsiElement decl = element.getParent();
        if (decl == null || decl.getNode() == null
                || decl.getNode().getElementType() != MoxieElementTypes.NAME_DECL) {
            return false;
        }
        PsiElement owner = decl.getParent();
        if (owner == null || owner.getNode() == null) {
            return false;
        }
        IElementType type = owner.getNode().getElementType();
        return type == MoxieElementTypes.TYPE_DECL || type == MoxieElementTypes.ENUM_DECL;
    }

    /**
     * `pkg.Type{...}`: the qualifier is an imported package and a brace follows
     * the selected name, which is a composite literal, so the selected name is a
     * type. The qualifier keeps the identifier colour - it is a package.
     */
    private static boolean qualifiedLiteralType(PsiElement element, PsiFile file) {
        PsiElement dot = element.getNextSibling();
        if (dot == null || dot.getNode() == null || !".".equals(dot.getText())) {
            return false;
        }
        PsiElement qualifier = element.getPrevSibling();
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
        for (int i = 0; i < 3 && e != null; i++) {
            if (e.getNode() != null) {
                String text = e.getText();
                if ("{".equals(text)) {
                    return true;
                }
                if (!isIdentifier(e) && !".".equals(text)
                        && !"[".equals(text) && !"]".equals(text) && !"*".equals(text)) {
                    return false;
                }
            }
            e = e.getNextSibling();
        }
        return false;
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
}
