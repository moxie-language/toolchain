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
        // A dumb-aware annotator paints while the platform indexes, and that pass is
        // discarded when indexing ends - the file was coloured and then went back to
        // the lexer's colours. One restart once the project is smart puts the
        // annotations back on top and they stay there.
        com.intellij.openapi.project.DumbService.getInstance(project).runWhenSmart(() ->
                com.intellij.openapi.application.ApplicationManager.getApplication().invokeLater(() -> {
                    com.intellij.codeInsight.daemon.DaemonCodeAnalyzer analyzer =
                            com.intellij.codeInsight.daemon.DaemonCodeAnalyzer.getInstance(project);
                    if (analyzer != null) {
                        analyzer.restart();
                    }
                }));
    }
}
