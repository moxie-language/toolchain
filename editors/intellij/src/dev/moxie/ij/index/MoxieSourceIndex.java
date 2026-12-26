package dev.moxie.ij.index;

import com.intellij.openapi.project.Project;
import com.intellij.openapi.vfs.LocalFileSystem;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.openapi.vfs.VirtualFileManager;
import com.intellij.openapi.vfs.newvfs.BulkFileListener;
import com.intellij.openapi.vfs.newvfs.events.VFileEvent;
import com.intellij.lexer.Lexer;
import com.intellij.openapi.project.DumbAware;
import com.intellij.psi.tree.IElementType;
import dev.moxie.ij.lexer.MoxieLexer;
import dev.moxie.ij.lexer.MoxieTokens;
import dev.moxie.ij.run.MoxieSettings;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.io.File;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

/**
 * A resolver's memory: which names a package directory declares, and where an
 * import path lives on disk.
 *
 * <p>This is a scan of source text, not a platform stub index. It is built lazily
 * per directory and thrown away wholesale when any file under a root changes, so
 * there is no incremental bookkeeping to get wrong - a full re-scan of one package
 * is a few milliseconds and the trees involved are small.
 *
 * <p>What it buys the highlighter: a name that is not declared in the file being
 * looked at can still be known as a type, a function or a binding, and a name in
 * another package (`os.Stderr`, `codec.Envelope`) can be resolved through the
 * file's own imports.
 */
public final class MoxieSourceIndex implements DumbAware {
    /** Directories scanned so far, keyed by absolute path. */
    private final Map<String, Map<String, MoxieDecl>> byDir = new ConcurrentHashMap<>();
    /** Import path to directory, once located. */
    private final Map<String, String> importDirs = new ConcurrentHashMap<>();
    /** Import paths known NOT to exist, so the filesystem is asked once. */
    private final Map<String, Boolean> missing = new ConcurrentHashMap<>();

    /** Package directories keyed by their own name, built on first use. */
    private volatile Map<String, String> qualifierIndex;
    private final java.util.concurrent.atomic.AtomicBoolean buildingQualifiers =
            new java.util.concurrent.atomic.AtomicBoolean();
    private final java.util.Set<String> pending = java.util.concurrent.ConcurrentHashMap.newKeySet();
    private final Project project;

    public static MoxieSourceIndex getInstance(Project project) {
        return project.getService(MoxieSourceIndex.class);
    }

    public MoxieSourceIndex(Project project) {
        this.project = project;
        subscribe(project);
    }

    /** For tests: no project, no change subscription, synchronous scanning. */
    public MoxieSourceIndex() {
        this.project = null;
    }

    private void subscribe(Project project) {
        project.getMessageBus().connect().subscribe(VirtualFileManager.VFS_CHANGES, new BulkFileListener() {
            @Override
            public void after(@NotNull List<? extends VFileEvent> events) {
                for (VFileEvent e : events) {
                    String path = e.getPath();
                    if (path.endsWith(".mx") || path.endsWith("MANIFEST")) {
                        byDir.clear();
                        importDirs.clear();
                        missing.clear();
                        qualifierIndex = null;
                        return;
                    }
                }
            }
        });
    }

    /**
     * Declarations in one package directory. The first call schedules the scan and
     * answers empty; the daemon restarts when the scan lands.
     */
    public Map<String, MoxieDecl> decls(String dir) {
        Map<String, MoxieDecl> known = byDir.get(dir);
        if (known != null) {
            return known;
        }
        if (project == null && dir != null) {
            // No application to schedule against: used by the headless test.
            Map<String, MoxieDecl> scanned = new HashMap<>();
            File[] files = new File(dir).listFiles();
            if (files != null) {
                for (File f : files) {
                    if (!f.getName().endsWith(".mx")) {
                        continue;
                    }
                    String text = read(f);
                    if (text != null) {
                        scan(f.getPath(), text, scanned);
                    }
                }
            }
            byDir.put(dir, scanned);
            return scanned;
        }
        if (dir != null && pending.add(dir)) {
            pooled(() -> {
                Map<String, MoxieDecl> scanned = new HashMap<>();
                File[] files = new File(dir).listFiles();
                if (files != null) {
                    for (File f : files) {
                        if (!f.getName().endsWith(".mx")) {
                            continue;
                        }
                        String text = read(f);
                        if (text != null) {
                            scan(f.getPath(), text, scanned);
                        }
                    }
                }
                byDir.put(dir, scanned);
                restart();
            });
        }
        return java.util.Collections.emptyMap();
    }

    private void pooled(Runnable work) {
        com.intellij.openapi.application.ApplicationManager.getApplication()
                .executeOnPooledThread(() -> {
                    try {
                        work.run();
                    } catch (RuntimeException e) {
                        // A failed scan leaves the cache empty rather than lying:
                        // the next pass schedules it again.
                        pending.clear();
                    }
                });
    }

    /** Ask the daemon to re-run once the index has grown. */
    private void restart() {
        if (project == null) {
            return;
        }
        com.intellij.codeInsight.daemon.DaemonCodeAnalyzer analyzer =
                com.intellij.codeInsight.daemon.DaemonCodeAnalyzer.getInstance(project);
        if (analyzer == null) {
            return;
        }
        com.intellij.openapi.application.ApplicationManager.getApplication().invokeLater(analyzer::restart);
    }

    /** One declaration by name in a directory, or null. */
    /**
     * Nothing on this path blocks. A directory or a root that has not been scanned
     * yet is scheduled and an empty answer is returned for this pass, so the
     * highlighter paints what it can immediately and the daemon restarts once the
     * scan lands. This is the difference between colouring that waits for an index
     * and colouring that improves as one arrives.
     */
    public @Nullable MoxieDecl find(String dir, String name) {
        if (dir == null || name == null) {
            return null;
        }
        return decls(dir).get(name);
    }

    /**
     * The directory an import path names, or null. Resolution order is the same as
     * the toolchain's: the toolchain's own packages under MOXIEROOT, then the
     * layout checkout under each MOXIEPATH entry.
     */
    public @Nullable String resolveImportPath(String importPath) {
        if (importPath == null || importPath.isEmpty()) {
            return null;
        }
        String cached = importDirs.get(importPath);
        if (cached != null) {
            return cached;
        }
        if (missing.containsKey(importPath)) {
            return null;
        }
        for (String root : roots()) {
            // The toolchain keeps its stdlib under src/, its own packages under
            // pkg/, and `moxielang.dev/x` names one of those directly. A
            // repository import path is the whole path under the root.
            List<String> candidates = new ArrayList<>();
            if (importPath.startsWith("moxielang.dev/")) {
                String rest = importPath.substring("moxielang.dev/".length());
                candidates.add(root + "/" + rest);
                candidates.add(root + "/pkg/" + rest);
                candidates.add(root + "/src/" + rest);
            } else {
                candidates.add(root + "/" + importPath);
                candidates.add(root + "/src/" + importPath);
                candidates.add(root + "/pkg/" + importPath);
            }
            for (String candidate : candidates) {
                File dir = new File(candidate);
                if (dir.isDirectory()) {
                    importDirs.put(importPath, dir.getPath());
                    return dir.getPath();
                }
            }
        }
        missing.put(importPath, Boolean.TRUE);
        return null;
    }

    private static List<String> roots() {
        List<String> roots = new ArrayList<>();
        // The setting lives in an Application service, which does not exist when
        // this class is exercised outside the IDE; the environment is then the
        // whole answer.
        MoxieSettings settings = MoxieSettings.getInstance();
        if (settings != null) {
            MoxieSettings.Settings s = settings.getState();
            if (s.moxieRoot != null && !s.moxieRoot.isBlank()) {
                roots.add(s.moxieRoot);
            }
        }
        for (String env : new String[]{"MOXIEROOT", "MOXIEPATH"}) {
            String v = System.getenv(env);
            if (v != null && !v.isBlank()) {
                for (String part : v.split(File.pathSeparator)) {
                    if (!part.isBlank()) {
                        roots.add(part);
                    }
                }
            }
        }
        return roots;
    }

    private static String read(File f) {
        try {
            return new String(java.nio.file.Files.readAllBytes(f.toPath()), java.nio.charset.StandardCharsets.UTF_8);
        } catch (java.io.IOException e) {
            return null;
        }
    }

    // ---- the scan ---------------------------------------------------------

    /**
     * Records every package-scope declaration in one file.
     *
     * <p>Entries inside `type (` and `enum (` blocks are line-based: Moxie writes
     * one entry per line, and a name that begins a line inside such a block is that
     * block's next entry. That is a weaker rule than a parse and the only one a
     * token scan can apply, so a one-line group (`type (A int32; B int32)`) is
     * skipped rather than guessed at.
     */
    public static void scan(String path, String text, Map<String, MoxieDecl> into) {
        List<IElementType> types = new ArrayList<>();
        List<Integer> starts = new ArrayList<>();
        List<String> texts = new ArrayList<>();
        Lexer lexer = new MoxieLexer();
        lexer.start(text);
        while (lexer.getTokenType() != null) {
            IElementType t = lexer.getTokenType();
            if (t != com.intellij.psi.TokenType.WHITE_SPACE
                    && !isComment(t)) {
                types.add(t);
                starts.add(lexer.getTokenStart());
                texts.add(text.substring(lexer.getTokenStart(), lexer.getTokenEnd()));
            }
            lexer.advance();
        }
        int n = types.size();
        int i = 0;
        while (i < n) {
            IElementType t = types.get(i);
            if (t == MoxieTokens.TYPE && i + 1 < n) {
                if (types.get(i + 1) == MoxieTokens.LPAREN) {
                    int end = matching(types, i + 1);
                    // Only entries at the group's own brace depth: a struct's fields
                    // are indented the same way and are not type declarations.
                    int depth = 0;
                    for (int j = i + 2; j < end && j < n; j++) {
                        IElementType tj = types.get(j);
                        if (tj == MoxieTokens.LBRACE) { depth++; continue; }
                        if (tj == MoxieTokens.RBRACE) { depth--; continue; }
                        if (depth == 0 && tj == MoxieTokens.IDENTIFIER && lineStart(text, starts, j)) {
                            into.put(texts.get(j), new MoxieDecl(MoxieDecl.Kind.TYPE, path, starts.get(j)));
                        }
                    }
                    i = end + 1;
                    continue;
                }
                if (types.get(i + 1) == MoxieTokens.IDENTIFIER) {
                    into.put(texts.get(i + 1), new MoxieDecl(MoxieDecl.Kind.TYPE, path, starts.get(i + 1)));
                    // Past the type's body, so a struct's fields are not read as
                    // package-scope bindings.
                    i = skipBody(types, i + 2);
                    continue;
                }
            }
            if (t == MoxieTokens.ENUM && i + 1 < n && types.get(i + 1) == MoxieTokens.LPAREN) {
                int end = matching(types, i + 1);
                for (int j = i + 2; j < end && j < n; j++) {
                    if (types.get(j) == MoxieTokens.IDENTIFIER && lineStart(text, starts, j)) {
                        into.put(texts.get(j), new MoxieDecl(MoxieDecl.Kind.BINDING, path, starts.get(j)));
                    }
                }
                i = end + 1;
                continue;
            }
            if (t == MoxieTokens.FUNC && i + 1 < n) {
                int j = i + 1;
                if (types.get(j) == MoxieTokens.LPAREN) {
                    j = matching(types, j) + 1;
                }
                if (j < n && types.get(j) == MoxieTokens.IDENTIFIER) {
                    into.put(texts.get(j), new MoxieDecl(MoxieDecl.Kind.FUNC, path, starts.get(j)));
                    j++;
                }
                i = skipBody(types, j);
                continue;
            }
            if (t == MoxieTokens.IMPORT && i + 1 < n) {
                if (types.get(i + 1) == MoxieTokens.LPAREN) {
                    i = matching(types, i + 1) + 1;
                    continue;
                }
                i += 2;
                continue;
            }
            if (t == MoxieTokens.IDENTIFIER && lineStart(text, starts, i)) {
                // A package-scope binding: `Name [Type] = ...`, `Name Type`, or a
                // comma-separated run of names before one type.
                int j = i;
                List<Integer> names = new ArrayList<>();
                while (j < n && types.get(j) == MoxieTokens.IDENTIFIER) {
                    names.add(j);
                    j++;
                    if (j < n && types.get(j) == MoxieTokens.COMMA) {
                        j++;
                        continue;
                    }
                    break;
                }
                boolean binding = j < n && (types.get(j) == MoxieTokens.ASSIGN
                        || types.get(j) == MoxieTokens.IDENTIFIER
                        || isTypeStart(types.get(j)));
                if (binding) {
                    for (int k : names) {
                        into.put(texts.get(k), new MoxieDecl(MoxieDecl.Kind.BINDING, path, starts.get(k)));
                    }
                }
                i = Math.max(j, i + 1);
                continue;
            }
            i++;
        }
    }

    private static boolean isComment(IElementType t) {
        return t == MoxieTokens.LINE_COMMENT || t == MoxieTokens.BLOCK_COMMENT;
    }

    private static boolean isTypeStart(IElementType t) {
        return t == MoxieTokens.LBRACK || t == MoxieTokens.MAP || t == MoxieTokens.CHAN
                || t == MoxieTokens.STRUCT || t == MoxieTokens.INTERFACE || t == MoxieTokens.FUNC
                || t == MoxieTokens.MUL || t == MoxieTokens.ARROW;
    }

    /** True when a newline separates the previous token from this one. */
    private static boolean lineStart(String text, List<Integer> starts, int i) {
        if (i == 0) {
            return true;
        }
        int from = Math.min(starts.get(i - 1) + 1, text.length());
        int to = Math.min(starts.get(i), text.length());
        for (int k = from; k < to; k++) {
            if (text.charAt(k) == '\n') {
                return true;
            }
        }
        return false;
    }

    private static int matching(List<IElementType> types, int open) {
        IElementType kind = types.get(open);
        IElementType close = kind == MoxieTokens.LPAREN ? MoxieTokens.RPAREN
                : kind == MoxieTokens.LBRACE ? MoxieTokens.RBRACE : MoxieTokens.RBRACK;
        int depth = 0;
        for (int i = open; i < types.size(); i++) {
            if (types.get(i) == kind) {
                depth++;
            } else if (types.get(i) == close) {
                depth--;
                if (depth == 0) {
                    return i;
                }
            }
        }
        return types.size();
    }

    /** Index just past a function body, or past its signature when it has none. */
    private static int skipBody(List<IElementType> types, int from) {
        int n = types.size();
        int i = from;
        while (i < n) {
            IElementType t = types.get(i);
            if (t == MoxieTokens.LBRACE) {
                return matching(types, i) + 1;
            }
            if (t == MoxieTokens.SEMI) {
                return i + 1;
            }
            if (t == MoxieTokens.FUNC || t == MoxieTokens.TYPE || t == MoxieTokens.ENUM
                    || t == MoxieTokens.IMPORT) {
                return i;
            }
            i++;
        }
        return n;
    }

    /**
     * The directory whose package name is `name`, for a qualifier with no import.
     *
     * <p>Moxie code in this tree writes `fmt.Sprint` and `codec.Envelope` without
     * importing them - the qualifier is the package's own name. So a qualifier
     * that is not in the file's imports is looked up by walking the roots once and
     * keying every directory that holds .mx files by its last path segment.
     */
    public @Nullable String dirForQualifier(String name) {
        if (name == null || name.isEmpty()) {
            return null;
        }
        Map<String, String> known = qualifierDirs();
        if (known.isEmpty()) {
            buildQualifiersAsync();
        }
        return known.get(name);
    }

    private Map<String, String> qualifierDirs() {
        Map<String, String> known = qualifierIndex;
        if (known != null) {
            return known;
        }
        if (project != null && !buildingQualifiers.compareAndSet(false, true)) {
            return java.util.Collections.emptyMap();
        }
        Map<String, String> built = new HashMap<>();
        for (String root : roots()) {
            // src/ and pkg/ first: a name found there is the one the compiler
            // links. Then the root, which covers a repository checkout.
            for (String sub : new String[]{"/src", "/pkg", ""}) {
                walk(new File(root + sub), built, 0);
            }
        }
        qualifierIndex = built;
        restart();
        return built;
    }

    /** The package-name walk, scheduled off the annotator thread. */
    private void buildQualifiersAsync() {
        if (qualifierIndex != null || buildingQualifiers.get()) {
            return;
        }
        pooled(this::qualifierDirs);
    }

    private static void walk(File dir, Map<String, String> into, int depth) {
        if (dir == null || depth > 6 || !dir.isDirectory()) {
            return;
        }
        String base = dir.getName();
        // legacy/ is the Go bootstrap compiler's own stdlib copy - `fmt` there is
        // Go's, not Moxie's - and a build tree holds stale copies of everything.
        if (depth > 0 && (base.equals("legacy") || base.equals("editors") || base.equals("docs")
                || base.equals("tests") || base.equals("vendor") || base.startsWith("."))) {
            return;
        }
        File[] files = dir.listFiles();
        if (files == null) {
            return;
        }
        boolean hasSource = false;
        for (File f : files) {
            if (f.getName().endsWith(".mx")) {
                hasSource = true;
                break;
            }
        }
        if (hasSource) {
            // The first directory with a given name wins: roots are ordered
            // toolchain-first, which is the resolution order the compiler uses.
            into.putIfAbsent(dir.getName(), dir.getPath());
        }
        for (File f : files) {
            if (f.isDirectory() && !f.getName().startsWith(".")) {
                walk(f, into, depth + 1);
            }
        }
    }

    /** Convenience for callers holding a VirtualFile. */
    public @Nullable String dirOf(VirtualFile file) {
        if (file == null || file.getParent() == null) {
            return null;
        }
        return file.getParent().getPath();
    }

    /** The file's own package directory, as a File the caller may not need. */
    public static @Nullable File fileFor(String path) {
        VirtualFile vf = LocalFileSystem.getInstance().findFileByPath(path);
        return vf == null ? null : new File(vf.getPath());
    }
}
