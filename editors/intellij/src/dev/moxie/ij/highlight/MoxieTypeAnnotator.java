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
 * <p>Four sources, in the order they are checked:
 *
 * <ol>
 *   <li>the parse tree: any identifier inside a TYPE_EXPR that is not wrapped in
 *       a NAME_DECL is a type name, and a TYPE_DECL's own name is one;</li>
 *   <li>a name this file declares with {@code type} or {@code enum}, wherever it
 *       appears - a conversion, a generic argument, a composite literal;</li>
 *   <li>a qualified name whose qualifier is an imported package and which is
 *       followed by a brace, i.e. {@code bytes.Buffer{...}};</li>
 *   <li>nothing else. A call and a conversion are the same syntax, so a name
 *       from another package used as {@code pkg.T(x)} stays plain rather than
 *       claiming to be a type it might not be.</li>
 * </ol>
 */
public final class MoxieTypeAnnotator implements Annotator {
    public static final TextAttributesKey TYPE_NAME =
            TextAttributesKey.createTextAttributesKey("MOXIE_TYPE_NAME", DefaultLanguageHighlighterColors.CLASS_NAME);

    private static final Key<CachedValue<Set<String>>> DECLARED = Key.create("moxie.declaredTypes");
    private static final Key<CachedValue<Set<String>>> PACKAGES = Key.create("moxie.importedPackages");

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
        if (inTypePosition(element) || declaredName(element) || declaredType(file, text)
                || qualifiedLiteralType(element, file)) {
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
     * `func(w io.Writer)` from colouring `w`.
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
            if (type == MoxieElementTypes.BLOCK || type == MoxieElementTypes.FUNC_DECL) {
                return false;
            }
            up = up.getParent();
        }
        return false;
    }

    /** The name a `type` or `enum` declaration introduces. */
    private static boolean declaredName(PsiElement element) {
        PsiElement decl = element.getParent();
        if (decl == null || decl.getNode() == null) {
            return false;
        }
        if (decl.getNode().getElementType() != MoxieElementTypes.NAME_DECL) {
            return false;
        }
        PsiElement owner = decl.getParent();
        if (owner == null || owner.getNode() == null) {
            return false;
        }
        IElementType type = owner.getNode().getElementType();
        return type == MoxieElementTypes.TYPE_DECL || type == MoxieElementTypes.ENUM_DECL;
    }

    /** A bare identifier that names a type this file declares. */
    private static boolean declaredType(PsiFile file, String name) {
        return declaredTypes(file).contains(name);
    }

    /**
     * `pkg.Type{...}`: the qualifier is an imported package and a brace follows
     * the selected name, which is a composite literal, so the selected name is a
     * type. The qualifier itself keeps the identifier colour - it is a package,
     * not a type.
     */
    private static boolean qualifiedLiteralType(PsiElement element, PsiFile file) {
        PsiElement dot = element.getNextSibling();
        if (dot == null || dot.getNode() == null || dot.getTextLength() != 1 || !".".equals(dot.getText())) {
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
                if (!isIdentifier(e) && !".".equals(text)) {
                    return false;
                }
            }
            e = e.getNextSibling();
        }
        return false;
    }

    private static Set<String> declaredTypes(PsiFile file) {
        return CachedValuesManager.getCachedValue(file, DECLARED, () -> {
            Set<String> names = new HashSet<>();
            collect(file, MoxieElementTypes.TYPE_DECL, names);
            collect(file, MoxieElementTypes.ENUM_DECL, names);
            return CachedValueProvider.Result.create(names, file);
        });
    }

    /** Adds the declared name of every declaration of one kind in the file. */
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
                    if (!isIdentifier(leaf)) {
                        continue;
                    }
                    names.add(leaf.getText());
                }
            }
            return CachedValueProvider.Result.create(names, file);
        });
    }
}
