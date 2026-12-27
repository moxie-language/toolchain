package dev.moxie.ij.index;

import com.intellij.codeInsight.navigation.actions.GotoDeclarationHandler;
import com.intellij.openapi.editor.Editor;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.vfs.LocalFileSystem;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.PsiManager;
import org.jetbrains.annotations.Nullable;

/**
 * Ctrl-click navigation for names the index can resolve.
 *
 * <p>The plugin has no PSI reference graph - our tokens carry no references - so
 * navigation is answered here instead: the caret's token is resolved to a
 * declaration (file and offset) and the element at that offset is returned.
 */
public final class MoxieGotoDeclarationHandler implements GotoDeclarationHandler, com.intellij.openapi.project.DumbAware {
    @Override
    public PsiElement @Nullable [] getGotoDeclarationTargets(@Nullable PsiElement source, int offset, Editor editor) {
        if (source == null) {
            return null;
        }
        PsiFile file = source.getContainingFile();
        if (file == null) {
            return null;
        }
        PsiElement at = file.findElementAt(offset);
        if (at == null) {
            return null;
        }
        // The caret at the end of a name sits on the NEXT token - `(` after `Foo(`, `;` after a
        // field - so a click on the last character missed. Step back one offset when the leaf
        // is not an identifier.
        if (at.getNode() == null || at.getNode().getElementType() != dev.moxie.ij.lexer.MoxieTokens.IDENTIFIER) {
            PsiElement within = offset > 0 ? file.findElementAt(offset - 1) : null;
            if (within != null && within.getNode() != null
                    && within.getNode().getElementType() == dev.moxie.ij.lexer.MoxieTokens.IDENTIFIER) {
                at = within;
            } else {
                return null;
            }
        }
        Project project = file.getProject();
        // The compiler's own answer first: it covers members, locals and fields, where the
        // name index below can only answer for package-level names.
        dev.moxie.ij.tool.MoxieSymbols.Sym sym = dev.moxie.ij.tool.MoxieSymbols.at(
                file, at.getTextRange().getStartOffset(), at.getTextRange().getEndOffset());
        if (sym != null && !"other".equals(sym.kind())) {
            VirtualFile declFile = LocalFileSystem.getInstance().findFileByPath(sym.declPath());
            if (declFile != null) {
                PsiFile target = PsiManager.getInstance(project).findFile(declFile);
                if (target != null) {
                    PsiElement declaration = target.findElementAt(sym.declOffset());
                    if (declaration != null) {
                        System.err.println("DBG-goto " + at.getText() + "@"
                                + at.getTextRange().getStartOffset() + ".." + at.getTextRange().getEndOffset()
                                + " -> symbols " + sym.kind() + " " + sym.name() + " len=" + sym.length()
                                + " " + sym.declPath() + "@" + sym.declOffset());
                        return new PsiElement[]{declaration};
                    }
                }
            }
        }
        System.err.println("DBG-goto " + at.getText() + "@"
                + at.getTextRange().getStartOffset() + ".." + at.getTextRange().getEndOffset()
                + " -> no symbol; falling back to the name index");
        MoxieResolver resolver = new MoxieResolver(MoxieSourceIndex.getInstance(project));
        MoxieDecl decl = resolver.resolve(at);
        if (decl == null) {
            System.err.println("DBG-goto " + at.getText() + "@" + offset + " -> unresolved");
            return null;
        }
        VirtualFile target = LocalFileSystem.getInstance().findFileByPath(decl.path);
        if (target == null) {
            return null;
        }
        PsiFile targetFile = PsiManager.getInstance(project).findFile(target);
        if (targetFile == null) {
            return null;
        }
        PsiElement declaration = targetFile.findElementAt(decl.offset);
        System.err.println("DBG-goto " + at.getText() + "@" + offset + " -> " + decl.kind + " "
                + decl.path + "@" + decl.offset + " landed="
                + (declaration == null ? "null" : "'" + declaration.getText() + "'"));
        if (declaration == null) {
            return null;
        }
        return new PsiElement[]{declaration};
    }
}
