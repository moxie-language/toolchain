package dev.moxie.ij.index;

import com.intellij.openapi.project.Project;
import com.intellij.openapi.startup.StartupActivity;
import org.jetbrains.annotations.NotNull;

/**
 * Builds the package-name table once, after the project opens.
 *
 * <p>It runs in the background because the walk touches thousands of directories,
 * and the annotator must never wait for it: a table built on the annotator thread
 * is a highlighting pass that stalls part-way through a file.
 */
public final class MoxieIndexStartup implements StartupActivity.Background {
    @Override
    public void runActivity(@NotNull Project project) {
        MoxieSourceIndex index = MoxieSourceIndex.getInstance(project);
        if (index != null) {
            index.warmUp();
        }
    }
}
