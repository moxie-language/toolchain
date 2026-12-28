package dev.moxie.ij.psi;

import com.intellij.lang.ASTNode;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.project.Project;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.PsiNamedElement;
import com.intellij.psi.impl.source.tree.LeafPsiElement;
import com.intellij.util.IncorrectOperationException;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

/**
 * An identifier, named.
 *
 * <p>The plugin has no typed PSI tree - the parser produces nested nodes but every leaf was a
 * generic {@code PsiElement} - and the platform will not rename what is not named. This is the
 * one class that makes a name a name: it covers uses as well as declarations, because the
 * declarations that matter (a type name after {@code type}, a function name after {@code func}, a
 * package binding) are plain identifier tokens, and a member name inside a NAME_DECL is one of
 * these too.
 *
 * <p>Rename works through this: F2 on an identifier makes it the refactoring target, the
 * references ({@link MoxieReference}) resolve to declarations, and the platform rewrites every
 * reference that resolves to the same element.
 */
public final class MoxieIdent extends LeafPsiElement implements PsiNamedElement {

    public MoxieIdent(@NotNull ASTNode node) {
        super(node.getElementType(), node.getChars());
    }

    @Override
    public @NotNull String getName() {
        return getText();
    }

    @Override
    public @NotNull PsiElement setName(@NotNull String newName) throws IncorrectOperationException {
        if (newName.isEmpty()) {
            throw new IncorrectOperationException("a name cannot be empty");
        }
        Project project = getProject();
        PsiFile file = getContainingFile();
        Document doc = PsiDocumentManager.getInstance(project).getDocument(file);
        if (doc == null) {
            throw new IncorrectOperationException("no document for " + file.getName());
        }
        final int start = getTextRange().getStartOffset();
        final int end = getTextRange().getEndOffset();
        // The document is the source of truth and PSI is rebuilt from it: editing the PSI tree
        // directly would leave the two disagreeing until the next reparse.
        doc.replaceString(start, end, newName);
        PsiDocumentManager.getInstance(project).commitDocument(doc);
        return this;
    }
}
