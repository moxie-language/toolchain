package dev.moxie.ij;

import com.intellij.openapi.actionSystem.AnActionEvent;
import com.intellij.openapi.actionSystem.CommonDataKeys;
import com.intellij.openapi.command.WriteCommandAction;
import com.intellij.openapi.fileEditor.FileEditorManager;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.vfs.VfsUtil;
import com.intellij.openapi.vfs.VirtualFile;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.io.IOException;
import java.nio.charset.StandardCharsets;

/** Shared plumbing for the two New actions. */
final class MoxieNewFileSupport {
    private MoxieNewFileSupport() {
    }

    /** The directory a New action should write into: the selection, or its parent. */
    static @Nullable VirtualFile targetDirectory(@NotNull AnActionEvent e) {
        VirtualFile file = e.getData(CommonDataKeys.VIRTUAL_FILE);
        if (file == null) {
            return null;
        }
        return file.isDirectory() ? file : file.getParent();
    }

    /**
     * The package path for a directory: its name, or the path from the project base when
     * the directory sits several levels down inside it.
     */
    static String packageName(Project project, VirtualFile dir) {
        String base = project.getBasePath();
        String path = dir.getPath();
        if (base != null && path.startsWith(base) && path.length() > base.length() + 1) {
            String relative = path.substring(base.length() + 1);
            return sanitise(relative);
        }
        return sanitise(dir.getName());
    }

    private static String sanitise(String path) {
        StringBuilder out = new StringBuilder();
        for (int i = 0; i < path.length(); i++) {
            char c = path.charAt(i);
            boolean ok = Character.isLetterOrDigit(c) || c == '_' || c == '.' || c == '/';
            out.append(ok ? c : '_');
        }
        String text = out.toString();
        return text.isEmpty() ? "main" : text;
    }

    static void create(Project project, VirtualFile dir, String name, String text) {
        WriteCommandAction.runWriteCommandAction(project, () -> {
            try {
                VirtualFile created = dir.findChild(name);
                if (created == null) {
                    created = dir.createChildData(MoxieNewFileSupport.class, name);
                }
                VfsUtil.saveText(created, text);
                FileEditorManager.getInstance(project).openFile(created, true);
            } catch (IOException ex) {
                com.intellij.openapi.ui.Messages.showErrorDialog(project,
                        "Could not create " + name + ": " + ex.getMessage(), "New Moxie File");
            }
        });
    }
}
