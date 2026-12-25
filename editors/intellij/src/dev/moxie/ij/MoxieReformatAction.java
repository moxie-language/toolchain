package dev.moxie.ij;

import com.intellij.openapi.actionSystem.AnAction;
import com.intellij.openapi.actionSystem.AnActionEvent;
import com.intellij.openapi.actionSystem.CommonDataKeys;
import com.intellij.openapi.command.WriteCommandAction;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.fileEditor.FileDocumentManager;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.ui.Messages;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiFile;
import org.jetbrains.annotations.NotNull;

/**
 * Reformat Code for a Moxie file.
 *
 * <p>The platform's reformat path is driven by a FormattingModelBuilder, which
 * this plugin does not have and should not have: the layout rules live in
 * `moxiefmt`, not in the IDE. This action is the entry point that runs the tool
 * and replaces the document in one command, so a reformat is a single undo step.
 */
public final class MoxieReformatAction extends AnAction {
    @Override
    public void update(@NotNull AnActionEvent e) {
        e.getPresentation().setEnabledAndVisible(isMoxieFile(e) && MoxieReformat.available());
    }

    private static boolean isMoxieFile(@NotNull AnActionEvent e) {
        VirtualFile vf = e.getData(CommonDataKeys.VIRTUAL_FILE);
        return vf != null && "mx".equalsIgnoreCase(vf.getExtension());
    }

    @Override
    public void actionPerformed(@NotNull AnActionEvent e) {
        Project project = e.getProject();
        VirtualFile vf = e.getData(CommonDataKeys.VIRTUAL_FILE);
        if (project == null || vf == null) return;
        Document doc = FileDocumentManager.getInstance().getDocument(vf);
        if (doc == null) return;
        String before = doc.getText();
        String after = MoxieReformat.reformat(before);
        if (after == null) {
            Messages.showErrorDialog(project,
                    "moxiefmt is not configured or failed. Set its path in Settings > Languages & Frameworks > Moxie.",
                    "Reformat Moxie File");
            return;
        }
        if (after.equals(before)) return;
        WriteCommandAction.runWriteCommandAction(project, "Reformat Moxie File", null, () -> {
            doc.setText(after);
            PsiDocumentManager.getInstance(project).commitDocument(doc);
        }, (PsiFile) null);
    }
}
