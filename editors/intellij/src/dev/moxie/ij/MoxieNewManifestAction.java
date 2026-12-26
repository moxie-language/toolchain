package dev.moxie.ij;

import com.intellij.openapi.actionSystem.ActionUpdateThread;
import com.intellij.openapi.actionSystem.AnAction;
import com.intellij.openapi.actionSystem.AnActionEvent;
import com.intellij.openapi.project.DumbAware;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.vfs.VirtualFile;
import org.jetbrains.annotations.NotNull;

/**
 * New > MANIFEST: the tree's own path and an empty require block.
 *
 * <p>The `repo` line is mandatory for a MANIFEST that exists - the compiler resolves every
 * package under it - so it is written rather than left to be remembered.
 */
public final class MoxieNewManifestAction extends AnAction implements DumbAware {
    public MoxieNewManifestAction() {
        super("MANIFEST", "Create a Moxie MANIFEST", null);
    }

    @Override
    public void actionPerformed(@NotNull AnActionEvent e) {
        Project project = e.getProject();
        VirtualFile dir = MoxieNewFileSupport.targetDirectory(e);
        if (project == null || dir == null) {
            return;
        }
        String repo = MoxieNewFileSupport.packageName(project, dir);
        String text = "repo " + repo + "\n\nrequire (\n)\n";
        MoxieNewFileSupport.create(project, dir, "MANIFEST", text);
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
