package dev.moxie.ij.psi;

import com.intellij.patterns.PlatformPatterns;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiReference;
import com.intellij.psi.PsiReferenceContributor;
import com.intellij.psi.PsiReferenceProvider;
import com.intellij.psi.PsiReferenceRegistrar;
import com.intellij.util.ProcessingContext;
import dev.moxie.ij.lexer.MoxieTokens;
import dev.moxie.ij.psi.MoxieElementTypes;
import org.jetbrains.annotations.NotNull;

/**
 * Every identifier in a Moxie file is a reference, except where it is the declaration.
 *
 * <p>Whether a name resolves is the resolver's business and it answers "no" for a local it cannot
 * place; a reference that resolves to nothing is still a reference, and the platform treats it as
 * unresolved rather than as an error. Declarations are left out so that a rename does not count
 * the declaration as one of its own usages.
 */
public final class MoxieReferenceContributor extends PsiReferenceContributor {

    @Override
    public void registerReferenceProviders(@NotNull PsiReferenceRegistrar registrar) {
        registrar.registerReferenceProvider(PlatformPatterns.psiElement(),
                new PsiReferenceProvider() {
                    @Override
                    public PsiReference @NotNull [] getReferencesByElement(
                            @NotNull PsiElement element, @NotNull ProcessingContext context) {
                        if (element.getNode() == null
                                || element.getNode().getElementType() != MoxieTokens.IDENTIFIER) {
                            return PsiReference.EMPTY_ARRAY;
                        }
                        if (isDeclarationName(element)) {
                            return PsiReference.EMPTY_ARRAY;
                        }
                        return new PsiReference[]{new MoxieReference(element)};
                    }
                });
    }

    /**
     * True when this identifier is the name being declared rather than a use of one: inside a
     * NAME_DECL, or the name that follows {@code type}, {@code func}, {@code var}.
     */
    static boolean isDeclarationName(@NotNull PsiElement element) {
        PsiElement parent = element.getParent();
        if (parent != null && parent.getNode() != null
                && (parent.getNode().getElementType() == MoxieElementTypes.NAME_DECL
                || parent.getNode().getElementType() == MoxieElementTypes.TYPE_DECL
                || parent.getNode().getElementType() == MoxieElementTypes.FUNC_DECL
                || parent.getNode().getElementType() == MoxieElementTypes.VAR_DECL
                || parent.getNode().getElementType() == MoxieElementTypes.SHORT_VAR_DECL
                || parent.getNode().getElementType() == MoxieElementTypes.VALUE_SPEC
                || parent.getNode().getElementType() == MoxieElementTypes.TYPE_SPEC
                || parent.getNode().getElementType() == MoxieElementTypes.IMPORT_SPEC)) {
            return true;
        }
        PsiElement prev = element.getPrevSibling();
        while (prev != null && prev.getNode() != null
                && prev.getNode().getElementType() == com.intellij.psi.TokenType.WHITE_SPACE) {
            prev = prev.getPrevSibling();
        }
        if (prev == null || prev.getNode() == null) {
            return false;
        }
        switch (prev.getNode().getElementType().toString()) {
            case "type", "func", "var", "const":
                return true;
            default:
                return false;
        }
    }
}
