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
import com.intellij.util.Alarm;
import com.intellij.openapi.util.TextRange;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiElement;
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
        String binary = binary(project);
        if (binary == null) {
            // Loud: with no binary there is no checking at all, and silence reads as clean
            // code. One warning naming the setting is the difference between "nothing is
            // wrong" and "nothing is running".
            List<Diag> none = new ArrayList<>();
            none.add(new Diag(file.getVirtualFile().getPath(), 0, 0,
                    "no moxie checker found: set the toolchain root in Settings > Tools > Moxie,"
                            + " or put mxtogo on PATH"));
            return none;
        }
        // The daemon re-runs a pass for reasons other than an edit, and a full package
        // type check is about a second. The answer for an unchanged document is the same
        // answer, so it is reused: this is the difference between laggy and calm.
        com.intellij.openapi.editor.Document doc =
                PsiDocumentManager.getInstance(project).getDocument(file);
        long stamp = doc == null ? -1 : doc.getModificationStamp();
        String key = file.getVirtualFile().getPath();
        // The checker reads the file system, so an unsaved buffer is invisible to it and the
        // diagnostics describe the text as it was last saved. Saving here is what the user
        // would do anyway, and it is the difference between an editor that keeps up and one
        // that reports yesterday's edit.
        if (doc != null && com.intellij.openapi.fileEditor.FileDocumentManager.getInstance()
                .isDocumentUnsaved(doc)) {
            // doAnnotate runs under a read action, so invokeAndWait here throws
            // ("calling invokeAndWait from read-action leads to possible deadlock") - and the
            // exception used to be swallowed, which left the checker type-checking the LAST
            // SAVED text. That is why an edit as plain as `var start int` produced no error:
            // the checker never saw it. The save is queued instead, and this pass answers from
            // the last saved text; the save changes the stamp, so the next pass re-checks.
            final com.intellij.openapi.editor.Document saveDoc = doc;
            com.intellij.openapi.application.ApplicationManager.getApplication().invokeLater(
                    () -> com.intellij.openapi.fileEditor.FileDocumentManager.getInstance()
                            .saveDocument(saveDoc));
            // Nothing is reported for a buffer the checker has not seen. The cached answer
            // describes the LAST SAVED text, so its line numbers belong to a document the user
            // has already edited: an error on line 14 of that text was being drawn on whatever
            // had moved into line 14 since. A diagnostic that names the wrong line is worse than
            // one that arrives a moment late - the save is queued, and the pass after it reports
            // against the text that is actually on screen.
            return null;
        }
        Cached cached = CACHE.get(key);
        if (cached != null && cached.stamp == stamp) {
            return cached.diagnostics;
        }
        // The compiler is never run from here. This pass executes inside a read action, and a
        // compiler process held under a read action blocks every write in the IDE: typing then
        // queues behind the type check, which is how a 42-second freeze happened on a package
        // with a cold cache. The pass arms a timer instead, and the timer runs the check on a
        // pooled thread where no lock is held.
        Alarm alarm = ALARMS.computeIfAbsent(key,
                k -> new Alarm(Alarm.ThreadToUse.POOLED_THREAD, project));
        alarm.cancelAllRequests();
        alarm.addRequest(() -> {
            com.intellij.openapi.application.ApplicationManager.getApplication()
                    .executeOnPooledThread(() -> {
                        runCheck(project, file);
                        com.intellij.openapi.application.ApplicationManager.getApplication()
                                .invokeLater(() -> {
                                    if (!project.isDisposed()) {
                                        com.intellij.codeInsight.daemon.DaemonCodeAnalyzer
                                                .getInstance(project).restart();
                                    }
                                });
                    });
        }, QUIET_MS);
        // Nothing is shown for text the checker has not seen: a diagnostic whose line numbers
        // describe an earlier document points at the wrong thing.
        return null;
    }

    /** Saves the file and runs the checker on a background thread, then caches the answer. */
    private static void runCheck(@NotNull Project project, @NotNull PsiFile file) {
        if (file.getVirtualFile() == null) {
            return;
        }
        final java.util.concurrent.atomic.AtomicBoolean saved =
                new java.util.concurrent.atomic.AtomicBoolean();
        com.intellij.openapi.application.ApplicationManager.getApplication().invokeAndWait(() -> {
            Document doc = PsiDocumentManager.getInstance(project).getDocument(file);
            if (doc != null) {
                com.intellij.openapi.fileEditor.FileDocumentManager.getInstance().saveDocument(doc);
            }
            saved.set(true);
        });
        if (!saved.get()) {
            return;
        }
        long stamp = PsiDocumentManager.getInstance(project).getDocument(file) == null
                ? -1
                : PsiDocumentManager.getInstance(project).getDocument(file).getModificationStamp();
        String key = file.getVirtualFile().getPath();
        String dir = new java.io.File(key).getParent();
        String binary = binary(project);
        if (binary == null || dir == null) {
            return;
        }
        List<Diag> out = new ArrayList<>();
        // A _test.mx file is not part of the package unless the check asks for it, so the
        // test's errors would never be reported. mxtogo is preferred for exactly this: it
        // has the -test switch.
        boolean testFile = file.getName().endsWith("_test.mx");
        GeneralCommandLine command = testFile
                ? new GeneralCommandLine(binary, "check", "-test", ".")
                : new GeneralCommandLine(binary, "check", ".");
        // The IDE's own environment is whatever launched it, which on a machine with a
        // second Go installation is a GOROOT the checker was not built with - and the
        // failure mode is that every package is refused and nothing is reported. The
        // values the toolchain was installed with are read directly.
        String goroot = environmentValue("GOROOT");
        if (goroot != null) {
            command.withEnvironment("GOROOT", goroot);
        }
        command.setWorkDirectory(dir);
        // Only a root that IS a source tree is passed on. A stale value in the environment -
        // an old install path the IDE inherited at launch - made every package fail to resolve
        // and the checker reported the toolchain, not the code.
        // Always set, empty when there is no explicit setting. An inherited value is not a
        // decision about this project, and leaving it in place is what made the checker load a
        // tree nobody chose; an empty value reads as "unset" to the toolchain, which then uses
        // its own recorded root.
        command.withEnvironment("MOXIEROOT", moxieRoot(project));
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
                // A check that never returned left no diagnostics, which is indistinguishable
                // from a clean file. Report the timeout so the absence is explained.
                out.add(new Diag(file.getVirtualFile().getPath(), 0, 0,
                        "moxie check did not finish within 20s: no diagnostics are shown for this file"));
                CACHE.put(key, new Cached(stamp, out));
                return;
            }
            String output = text.toString();
            int exit = handler.getExitCode();
            for (String line : output.split("\n")) {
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

            if (exit != 0 && out.isEmpty()) {
                // Only when nothing was reported: a checker that fails loudly is not this
                // case, and adding the banner first meant EVERY failing file carried it, on
                // top of the real diagnostics, at line one.
                // IntelliJ's process handler reports the command line as the first
                // "output" text, so the first line is what the plugin just ran, not what
                // the checker said. Skip it and report the checker's own words.
                String first = "";
                for (String line : output.strip().split("\n")) {
                    String t = line.trim();
                    if (t.isEmpty() || t.startsWith(binary) || t.contains(" check ")) {
                        continue;
                    }
                    first = t;
                    break;
                }
                if (first.isEmpty()) {
                    first = "no output";
                }
                out.add(new Diag(file.getVirtualFile().getPath(), 0, 0,
                        "moxie check failed (exit " + exit + "): " + first));
            }
        } catch (Exception e) {
            return;
        }
        CACHE.put(key, new Cached(stamp, out));
    }

    private static final java.util.concurrent.atomic.AtomicInteger APPLIES =
            new java.util.concurrent.atomic.AtomicInteger();

    @Override
    public void apply(@NotNull PsiFile file, @Nullable List<Diag> diagnostics,
                      @NotNull AnnotationHolder holder) {
        int n = APPLIES.incrementAndGet();
        if (n <= 3) {
            com.intellij.openapi.diagnostic.Logger.getInstance(MoxieCheckAnnotator.class)
                    .error("MOXIEPING annotate-apply=" + n + " file=" + file.getName()
                            + " diags=" + (diagnostics == null ? "null" : diagnostics.size()));
        }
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
            if (d.line == 0) {
                holder.newAnnotation(HighlightSeverity.WARNING, d.message)
                        .range(new TextRange(0, Math.min(document.getLineEndOffset(0),
                                document.getTextLength())))
                        .create();
                continue;
            }
            if (d.line > document.getLineCount()) {
                // Clamping to the last line put the squiggle wherever the file happened to end.
                continue;
            }
            int line = Math.max(1, d.line);
            int length = document.getTextLength();
            if (length == 0) {
                continue;
            }
            int start = document.getLineStartOffset(line - 1);
            int end = document.getLineEndOffset(line - 1);
            int column = Math.min(Math.max(1, d.column), Math.max(1, end - start + 1));
            // A diagnostic can point at the end of the buffer - the parser reports an unfinished
            // construct there - and a range of (length, length+1) is outside the element being
            // annotated, which the platform refuses with "Range must be inside element being
            // annotated". The last character is the place to point at.
            int at = Math.min(start + column - 1, end);
            at = Math.min(at, length - 1);
            TextRange range = new TextRange(at, Math.min(at + 1, length));
            // Mark the token the compiler pointed at rather than a fixed ten characters:
            // a range that starts at the column and runs past the line lands on whatever
            // follows, which is how a squiggle ends up somewhere the reader is not looking.
            PsiElement token = file.findElementAt(at);
            if (token != null && token.getTextRange().getEndOffset() <= length) {
                range = token.getTextRange();
            }
            holder.newAnnotation(HighlightSeverity.ERROR, d.message).range(range).create();
        }
    }

    /**
     * The compiler that has a `check` command.
     *
     * <p>Order matters: the toolchain under the configured root first, because its
     * `legacy/moxie` and `mxtogo` are the binaries this work was verified against; then
     * `mxtogo` from PATH; `moxie` last, because a stage4 build has no `check` subcommand
     * and prints its usage instead of a diagnostic.
     */
    private static @Nullable String binary(Project project) {
        String env = System.getenv("MOXIE_BIN");
        if (env != null && !env.isBlank() && new File(env).canExecute()) {
            return env;
        }
        // mxtogo first: it is the transpiling compiler this tree builds with, and it is the
        // one with a -test switch, which a _test.mx file needs.
        String mxtogo = onPath("mxtogo");
        if (mxtogo != null) {
            return mxtogo;
        }
        String root = moxieRoot(project);
        if (root != null && !root.isBlank()) {
            File legacy = new File(root, "legacy/moxie");
            if (legacy.canExecute()) {
                return legacy.getPath();
            }
        }
        return onPath("moxie") != null ? onPath("moxie") : "moxie";
    }

    /** Looks a program up on PATH, because the IDE's PATH is not the shell's. */
    private static @Nullable String onPath(String name) {
        String path = System.getenv("PATH");
        if (path == null) {
            return null;
        }
        for (String dir : path.split(File.pathSeparator)) {
            if (dir.isBlank()) {
                continue;
            }
            File candidate = new File(dir, name);
            if (candidate.canExecute()) {
                return candidate.getPath();
            }
        }
        return null;
    }

    /**
     * The MOXIEROOT to pass, or "" to pass none.
     *
     * <p>Only an explicit setting is honoured. The environment is NOT a source of truth here:
     * an IDE inherits whatever launched it, and a launch environment can name a tree that was
     * current months ago - which is exactly what happened. Such a tree still looks like a
     * source root, so no marker check can tell it from the right one; it simply lacks the
     * packages a program imports, and the checker then fails on a tree nobody chose.
     *
     * <p>The toolchain already records its own root (`moxie setroot` writes it), so with no
     * setting the variable is left unset and the checker answers for itself.
     */
    private static String moxieRoot(Project project) {
        MoxieSettings settings = MoxieSettings.getInstance();
        if (settings != null) {
            String root = settings.getState().moxieRoot;
            if (isSourceRoot(root)) {
                return root;
            }
        }
        return "";
    }

    /** A source tree is identified by a file only it has. */
    private static boolean isSourceRoot(@Nullable String path) {
        if (path == null || path.isBlank()) {
            return false;
        }
        return new File(path, "src/runtime/internal/sys/zversion.mx").isFile();
    }

    /** The root the toolchain itself recorded, from `moxie setroot`. */


    /**
     * A toolchain variable, from the environment or from the file the desktop sets it in.
     *
     * <p>The IDE inherits the environment of whatever started it, which is not the shell and
     * not the user systemd environment. {@code ~/.config/environment.d/*.conf} is where the
     * values actually live on this setup, so it is read as the fallback.
     */
    private static @Nullable String environmentValue(String name) {
        String value = System.getenv(name);
        if (value != null && !value.isBlank()) {
            return value;
        }
        String home = System.getProperty("user.home");
        if (home == null) {
            return null;
        }
        File dir = new File(home, ".config/environment.d");
        File[] files = dir.listFiles();
        if (files == null) {
            return null;
        }
        java.util.Arrays.sort(files);
        String found = null;
        for (File f : files) {
            try {
                for (String line : java.nio.file.Files.readAllLines(f.toPath())) {
                    String trimmed = line.trim();
                    if (trimmed.startsWith(name + "=")) {
                        found = trimmed.substring(name.length() + 1).trim();
                    }
                }
            } catch (Exception ignored) {
                // An unreadable file is skipped; the next one may hold the value.
            }
        }
        return found;
    }

    /** How long typing must stop before the compiler is asked anything. */
    private static final long QUIET_MS = 3000;

    /** The re-check scheduled after the quiet period, per file. */
    private static final java.util.Map<String, Alarm> ALARMS =
            new java.util.concurrent.ConcurrentHashMap<>();

    private static final java.util.Map<String, Cached> CACHE =
            new java.util.concurrent.ConcurrentHashMap<>();

    /** One file's last diagnostics and the document stamp they were computed for. */
    private static final class Cached {
        final long stamp;
        final List<Diag> diagnostics;

        Cached(long stamp, List<Diag> diagnostics) {
            this.stamp = stamp;
            this.diagnostics = diagnostics;
        }
    }
}
