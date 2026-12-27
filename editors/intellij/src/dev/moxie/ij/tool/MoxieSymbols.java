package dev.moxie.ij.tool;

import com.intellij.execution.configurations.GeneralCommandLine;
import com.intellij.execution.process.OSProcessHandler;
import com.intellij.execution.process.ProcessEvent;
import com.intellij.execution.process.ProcessListener;
import com.intellij.openapi.application.ApplicationManager;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.fileEditor.FileDocumentManager;
import com.intellij.openapi.project.DumbService;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.util.Key;
import com.intellij.openapi.project.ProjectManager;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiFile;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.io.File;
import java.util.HashMap;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.atomic.AtomicInteger;

/**
 * The compiler's answer to "where is this name declared".
 *
 * <p>{@code mxtogo symbols -file <path> .} prints one line per identifier in the file: use
 * offset, use length, kind, declaration file, declaration offset, name. The kinds are the ones
 * an editor needs - func, method, fieldfunc for a field of a function type, field, var, type,
 * const - so colouring and navigation read the same answer, and both come from the type checker
 * rather than from a scan of the text.
 *
 * <p>The command loads and type-checks the package, which is seconds, so it runs on a pooled
 * thread after a save and the answer is cached against the document's modification stamp. A
 * miss returns null and the caller falls back; when the map arrives the annotators are
 * restarted.
 */
public final class MoxieSymbols {

    /** Where a name is declared, and what kind of declaration it is. */
    public record Sym(String kind, String declPath, int declOffset, String name, int length) {
        public boolean isFunction() {
            return "func".equals(kind) || "method".equals(kind) || "fieldfunc".equals(kind);
        }

        /** True when this use occupies the offsets [start, start+length). */
        public boolean covers(int start, int offset) {
            return offset >= start && offset < start + Math.max(length, 1);
        }
    }

    private static final class Entry {
        final long stamp;
        final Map<Integer, Sym> byOffset;

        Entry(long stamp, Map<Integer, Sym> byOffset) {
            this.stamp = stamp;
            this.byOffset = byOffset;
        }
    }

    private static final Map<String, Entry> CACHE = new ConcurrentHashMap<>();
    private static final Map<String, Boolean> RUNNING = new ConcurrentHashMap<>();
    private static final AtomicInteger VERSION = new AtomicInteger();

    private MoxieSymbols() {
    }

    /** The symbol at an offset, or null while it is being asked for. */
    public static @Nullable Sym at(PsiFile file, int offset) {
        String path = file.getVirtualFile() == null ? null : file.getVirtualFile().getPath();
        if (path == null || !path.endsWith(".mx")) {
            return null;
        }
        long stamp = stampOf(file);
        Entry e = CACHE.get(path);
        if (e != null && e.stamp == stamp) {
            return lookup(e, offset);
        }
        schedule(file, path);
        return null;
    }

    /** A counter that changes when a map arrives, so callers can re-annotate. */
    public static int version() {
        return VERSION.get();
    }

    private static long stampOf(PsiFile file) {
        Document doc = PsiDocumentManager.getInstance(file.getProject()).getDocument(file);
        return doc == null ? -1 : doc.getModificationStamp();
    }

    /**
     * Queues a build of this file's map.
     *
     * <p>The caller is inside a read action - annotators run in one - so nothing here may ask
     * the platform to wait. The save happens on the EDT, where it is legal and where the
     * document is single-writer; the command then runs on a pooled thread.
     */
    private static void schedule(PsiFile file, String path) {
        if (RUNNING.putIfAbsent(path, Boolean.TRUE) != null) {
            return;
        }
        ApplicationManager.getApplication().invokeLater(() -> {
            Document doc = PsiDocumentManager.getInstance(file.getProject()).getDocument(file);
            if (doc != null) {
                // The compiler reads the disk. An unsaved buffer would answer in the previous
                // save's coordinates, which resolves names to whatever used to be at those
                // bytes.
                FileDocumentManager.getInstance().saveDocument(doc);
            }
            long stamp = stampOf(file);
            Entry cached = CACHE.get(path);
            if (cached != null && cached.stamp == stamp) {
                RUNNING.remove(path);
                return;
            }
            String binary = MoxieTool.binary(file.getProject());
            File dir = new File(path).getParentFile();
            if (binary == null || dir == null) {
                RUNNING.remove(path);
                return;
            }
            GeneralCommandLine command = new GeneralCommandLine(binary, "symbols", "-file", path, ".");
            command.setWorkDirectory(dir.getAbsolutePath());
            MoxieTool.applyEnvironment(command);
            Project project = file.getProject();
            ApplicationManager.getApplication().executeOnPooledThread(
                    () -> run(project, path, stamp, command));
        });
    }

    private static void run(@Nullable Project project, String path, long stamp, GeneralCommandLine command) {
        try {
            OSProcessHandler handler = new OSProcessHandler(command);
            StringBuilder text = new StringBuilder();
            handler.addProcessListener(new ProcessListener() {
                @Override
                public void onTextAvailable(@NotNull ProcessEvent event, @NotNull Key outputType) {
                    text.append(event.getText());
                }
            });
            handler.startNotify();
            if (!handler.waitFor(60000)) {
                handler.destroyProcess();
                return;
            }
            Map<Integer, Sym> parsed = parse(text.toString());
            System.err.println("DBG-symbols " + path + " " + parsed.size() + " entries");
            CACHE.put(path, new Entry(stamp, parsed));
            VERSION.incrementAndGet();
            restartAnnotators(project);
        } catch (Exception ignored) {
            // A toolchain that cannot answer leaves the caller to its fallback.
        } finally {
            RUNNING.remove(path);
        }
    }

    /**
     * By range, not by exact offset: the caret that triggers a lookup can be anywhere on the
     * name, and IntelliJ reports the click point rather than the token's first byte.
     */
    private static Sym lookup(Entry e, int offset) {
        for (int d = 0; d <= 8; d++) {
            Sym s = e.byOffset.get(offset - d);
            if (s != null && s.covers(offset - d, offset)) {
                return s;
            }
        }
        return null;
    }

    /** Parses the tab-separated lines the command prints. */
    static Map<Integer, Sym> parse(String text) {
        Map<Integer, Sym> out = new HashMap<>();
        for (String line : text.split("\n")) {
            String[] f = line.split("\t");
            if (f.length < 6) {
                continue;
            }
            try {
                int offset = Integer.parseInt(f[0].trim());
                int length = Integer.parseInt(f[1].trim());
                out.put(offset, new Sym(f[2].trim(), f[3].trim(), Integer.parseInt(f[4].trim()),
                        f[5].trim(), length));
            } catch (NumberFormatException ignored) {
                // A line that is not a symbol is not an answer.
            }
        }
        return out;
    }

    private static void restartAnnotators(@Nullable Project project) {
        if (project == null) {
            project = ProjectManager.getInstance().getDefaultProject();
            if (project == null) {
                return;
            }
        }
        Project target = project;
        ApplicationManager.getApplication().invokeLater(() -> {
            if (!target.isDisposed() && !DumbService.isDumb(target)) {
                com.intellij.codeInsight.daemon.DaemonCodeAnalyzer.getInstance(target).restart();
            }
        });
    }
}
