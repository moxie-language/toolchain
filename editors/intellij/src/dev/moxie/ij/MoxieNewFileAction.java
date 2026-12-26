package dev.moxie.ij;

import com.intellij.openapi.actionSystem.ActionUpdateThread;
import com.intellij.openapi.actionSystem.AnAction;
import com.intellij.openapi.actionSystem.AnActionEvent;
import com.intellij.openapi.actionSystem.CommonDataKeys;
import com.intellij.openapi.command.WriteCommandAction;
import com.intellij.openapi.fileEditor.FileEditorManager;
import com.intellij.openapi.project.DumbAware;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.ui.Messages;
import com.intellij.openapi.vfs.VfsUtil;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiDirectory;
import org.jetbrains.annotations.NotNull;

/**
 * New > Moxie File: a `.mx` with its package line already in place.
 *
 * <p>The package line is what makes the file part of a package, and a new file that has to
 * have one typed by hand is a file that gets created wrong. The name comes from the
 * directory, because that is what the compiler uses.
 */
public final class MoxieNewFileAction extends AnAction implements DumbAware {
    public MoxieNewFileAction() {
        super("Moxie File", "Create a Moxie source file", null);
    }

    @Override
    public void actionPerformed(@NotNull AnActionEvent e) {
        Project project = e.getProject();
        VirtualFile dir = MoxieNewFileSupport.targetDirectory(e);
        if (project == null || dir == null) {
            return;
        }
        String name = Messages.showInputDialog(project, "File name:", "New Moxie File", null,
                "newfile.mx", null);
        if (name == null || name.isBlank()) {
            return;
        }
        if (!name.endsWith(".mx")) {
            name = name + ".mx";
        }
        String pkg = MoxieNewFileSupport.packageName(project, dir);
        String text = "package " + pkg + "\n\n";
        MoxieNewFileSupport.create(project, dir, name, text);
    }

    @Override
    public @NotNull ActionUpdateThread getActionUpdateThread() {
        return ActionUpdateThread.BGT;
    }

    @Override
    public void update(@NotNull AnActionEvent e) {
        e.getPresentation().setEnabledAndVisible(MoxieNewFileSupport.targetDirectory(e) != null);
    }
}
