package dev.moxie.ij.highlight;

import com.intellij.execution.configurations.GeneralCommandLine;
import com.intellij.execution.process.OSProcessHandler;
import com.intellij.execution.process.ProcessEvent;
import com.intellij.execution.process.ProcessListener;
import com.intellij.lang.annotation.AnnotationHolder;
import com.intellij.lang.annotation.ExternalAnnotator;
import com.intellij.lang.annotation.HighlightSeverity;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.util.TextRange;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiFile;
import dev.moxie.ij.run.MoxieSettings;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.io.File;
import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Errors from the Moxie compiler.
 *
 * <p>Everything the plugin can say on its own is syntax: it has a parser, not a type
 * checker. A name that resolves can still be the wrong type, a call can have the wrong
 * number of arguments, a field can not exist - so the diagnostics come from the compiler,
 * which is the only thing in this stack that knows.
 *
 * <p>It runs `moxie check`, a command that exists for this: the package graph is loaded and
 * type-checked and nothing is generated, so it is much cheaper than a build and it reports
 * the whole error list rather than the first one the build driver can continue past.
 */
public final class MoxieCheckAnnotator extends ExternalAnnotator<PsiFile, List<MoxieCheckAnnotator.Diag>> {
    /** One compiler diagnostic: a file, a one-based line and column, and a message. */
    public static final class Diag {
        final String path;
        final int line;
        final int column;
        final String message;

        Diag(String path, int line, int column, String message) {
            this.path = path;
            this.line = line;
            this.column = column;
            this.message = message;
        }
    }

    private static final Pattern DIAG =
            Pattern.compile("^(.*\\.mx):(\\d+):(\\d+): (.*)$");

    @Override
    public @Nullable PsiFile collectInformation(@NotNull PsiFile file) {
        return file;
    }

    @Override
    public @Nullable List<Diag> doAnnotate(@Nullable PsiFile file) {
        if (file == null || file.getVirtualFile() == null || file.getVirtualFile().getParent() == null) {
            return null;
        }
        Project project = file.getProject();
        File dir = new File(file.getVirtualFile().getParent().getPath());
        String binary = binary();
        if (binary == null) {
            return null;
        }
        GeneralCommandLine command = new GeneralCommandLine(binary, "check", ".");
        command.setWorkDirectory(dir);
        command.withEnvironment("MOXIEROOT", moxieRoot(project));
        List<Diag> out = new ArrayList<>();
        try {
            OSProcessHandler handler = new OSProcessHandler(command);
            StringBuilder text = new StringBuilder();
            handler.addProcessListener(new ProcessListener() {
                @Override
                public void onTextAvailable(@NotNull ProcessEvent event, @NotNull com.intellij.openapi.util.Key outputType) {
                    text.append(event.getText());
                }
            });
            handler.startNotify();
            if (!handler.waitFor(20000)) {
                handler.destroyProcess();
                return null;
            }
            for (String line : text.toString().split("\n")) {
                Matcher m = DIAG.matcher(line.trim());
                if (m.matches()) {
                    try {
                        out.add(new Diag(m.group(1), Integer.parseInt(m.group(2)),
                                Integer.parseInt(m.group(3)), m.group(4)));
                    } catch (NumberFormatException ignored) {
                        // A line that looks like a diagnostic but is not one is left out.
                    }
                }
            }
        } catch (Exception e) {
            return null;
        }
        return out;
    }

    @Override
    public void apply(@NotNull PsiFile file, @Nullable List<Diag> diagnostics,
                      @NotNull AnnotationHolder holder) {
        if (diagnostics == null || diagnostics.isEmpty() || file.getVirtualFile() == null) {
            return;
        }
        Document document = PsiDocumentManager.getInstance(file.getProject()).getDocument(file);
        if (document == null) {
            return;
        }
        String path = file.getVirtualFile().getPath();
        for (Diag d : diagnostics) {
            if (!path.equals(d.path)) {
                continue;
            }
            int line = Math.max(1, Math.min(d.line, document.getLineCount()));
            int start = document.getLineStartOffset(line - 1);
            int end = document.getLineEndOffset(line - 1);
            int column = Math.min(Math.max(1, d.column), Math.max(1, end - start + 1));
            int at = Math.min(start + column - 1, end);
            holder.newAnnotation(HighlightSeverity.ERROR, d.message)
                    .range(new TextRange(at, Math.max(at + 1, Math.min(at + 10, end))))
                    .create();
        }
    }

    /** The compiler binary: the toolchain under the configured root, else `moxie`. */
    private static @Nullable String binary() {
        String env = System.getenv("MOXIE_BIN");
        if (env != null && !env.isBlank() && new File(env).canExecute()) {
            return env;
        }
        MoxieSettings settings = MoxieSettings.getInstance();
        if (settings != null) {
            String root = settings.getState().moxieRoot;
            if (root != null && !root.isBlank()) {
                File candidate = new File(root, "legacy/moxie");
                if (candidate.canExecute()) {
                    return candidate.getPath();
                }
            }
        }
        return "moxie";
    }

    private static String moxieRoot(Project project) {
        MoxieSettings settings = MoxieSettings.getInstance();
        if (settings != null) {
            String root = settings.getState().moxieRoot;
            if (root != null && !root.isBlank()) {
                return root;
            }
        }
        String env = System.getenv("MOXIEROOT");
        return env == null ? "" : env;
    }
}
