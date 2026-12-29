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
        dev.moxie.ij.tool.MoxieSymbols.Sym sym =
                dev.moxie.ij.tool.MoxieSymbols.at(file, at.getTextRange().getStartOffset(), at.getText());
        // The caret on a declaration has nowhere to go: navigating would land on the name the user
        // is already looking at. Answering null lets the platform do what it does for a
        // declaration - offer usages - instead of a jump that appears to do nothing.
        if (sym != null && file.getVirtualFile() != null
                && sym.declPath().equals(file.getVirtualFile().getPath())) {
            com.intellij.openapi.editor.Document doc =
                    com.intellij.psi.PsiDocumentManager.getInstance(project).getDocument(file);
            if (doc != null) {
                int caretLine = doc.getLineNumber(at.getTextRange().getStartOffset()) + 1;
                if (caretLine == sym.declLine()) {
                    // On the declaration there is nowhere to jump, so what the user is asking for
                    // is where this name is used. The search runs the compiler, which cannot be
                    // started from a read action, so it is queued.
                    final dev.moxie.ij.tool.MoxieSymbols.Sym target = sym;
                    final String name = at.getText();
                    final Project p = project;
                    com.intellij.openapi.application.ApplicationManager.getApplication()
                            .invokeLater(() -> dev.moxie.ij.index.MoxieUsages.showChooser(p, name, target));
                    return null;
                }
            }
        }
        if (sym != null && !"other".equals(sym.kind())) {
            VirtualFile declFile = LocalFileSystem.getInstance().findFileByPath(sym.declPath());
            if (declFile != null) {
                PsiFile targetFile = PsiManager.getInstance(project).findFile(declFile);
                if (targetFile != null) {
                    PsiElement declaration = elementOnLine(targetFile, sym.declLine(), sym.name());
                    if (declaration != null) {
                        return new PsiElement[]{declaration};
                    }
                }
            }
        }
        // Nothing from the compiler: the name index answers package-level names.
        MoxieResolver resolver = new MoxieResolver(MoxieSourceIndex.getInstance(project));
        MoxieDecl decl = resolver.resolve(at);
        if (decl == null) {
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
        if (declaration == null) {
            return null;
        }
        return new PsiElement[]{declaration};
    }

    /** The identifier of this name on this line of a file, or null. */
    private static PsiElement elementOnLine(PsiFile file, int line, String name) {
        com.intellij.openapi.editor.Document doc =
                com.intellij.psi.PsiDocumentManager.getInstance(file.getProject()).getDocument(file);
        if (doc == null || line < 1 || line > doc.getLineCount() || name == null || name.isEmpty()) {
            return null;
        }
        int start = doc.getLineStartOffset(line - 1);
        int end = doc.getLineEndOffset(line - 1);
        String text = doc.getText(new com.intellij.openapi.util.TextRange(start, end));
        for (int idx = text.indexOf(name); idx >= 0; idx = text.indexOf(name, idx + 1)) {
            int after = idx + name.length();
            boolean leftOk = idx == 0 || !isIdentChar(text.charAt(idx - 1));
            boolean rightOk = after >= text.length() || !isIdentChar(text.charAt(after));
            if (leftOk && rightOk) {
                return file.findElementAt(start + idx);
            }
        }
        return null;
    }

    private static boolean isIdentChar(char c) {
        return Character.isLetterOrDigit(c) || c == '_';
    }
}
