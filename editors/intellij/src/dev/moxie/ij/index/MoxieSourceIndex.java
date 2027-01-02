package dev.moxie.ij.index;

import com.intellij.openapi.fileEditor.FileDocumentManager;

import com.intellij.openapi.editor.Document;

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
import java.util.Set;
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
    /**
     * Counts completed scans. A colouring model cached on a file must die when the index
     * grows, or the file keeps the answer it was given while the directory was still
     * unscanned - which is why a resolved name stayed plain until the file was edited.
     */
    public static final class IndexTracker implements com.intellij.openapi.util.ModificationTracker {
        private final java.util.concurrent.atomic.AtomicLong version =
                new java.util.concurrent.atomic.AtomicLong();

        @Override
        public long getModificationCount() {
            return version.get();
        }

        void bump() {
            version.incrementAndGet();
        }
    }

    public static final IndexTracker TRACKER = new IndexTracker();

    /** Directories scanned so far, keyed by absolute path. */
    private final Project project;
    private final Map<String, Map<String, MoxieDecl>> byDir = new ConcurrentHashMap<>();
    /** Import path to directory, once located. */
    private final Map<String, String> importDirs = new ConcurrentHashMap<>();
    /** Import paths known NOT to exist, so the filesystem is asked once. */
    private final Map<String, Boolean> missing = new ConcurrentHashMap<>();

    /** Struct type name to field name to that field's type name. */
    private static final Map<String, Map<String, String>> structFields = new ConcurrentHashMap<>();

    /**
     * Where each struct field is declared, keyed by struct type then field name.
     *
     * <p>{@link #structFields} answers "what type is this field", which is what colouring
     * and member-typing need; navigation needs the other half - the file and offset of the
     * FIELD token itself, so Ctrl-click on `ev.CreatedAt` lands on `CreatedAt int64` in the
     * struct declaration. The scanner already has both facts in hand while it walks the
     * body, so it records them together.
     */
    private static final Map<String, Map<String, MoxieDecl>> structFieldDecls = new ConcurrentHashMap<>();

    /**
     * Method sets, so the editor can answer "does this type implement that interface"
     * without walking every file's PSI on every pass.
     *
     * <p>`typeMethods` is keyed by the receiver's type name (`func (g *G) Marshal(...)`
     * contributes to `G`), `interfaceMethods` by the interface's name, and `typeDecls`
     * remembers where each type is declared so a marker can navigate to it. Keying by
     * name alone means two packages with a type of the same name share an entry; that is
     * the same assumption the struct tables above already make, and in this tree the
     * names are unique.
     */
    private static final Map<String, Map<String, Set<String>>> pkgTypeMethods =
            new ConcurrentHashMap<>();
    private static final Map<String, Map<String, Set<String>>> pkgInterfaceMethods =
            new ConcurrentHashMap<>();
    private static final Map<String, Map<String, Set<String>>> pkgInterfaceEmbeds =
            new ConcurrentHashMap<>();
    private static final Map<String, Map<String, MoxieDecl>> pkgTypeDecls =
            new ConcurrentHashMap<>();
    private static final Map<String, Map<String, Map<String, MoxieDecl>>> pkgIfaceMethodDecls =
            new ConcurrentHashMap<>();

    /**
     * A method's identity: name, parameter types and result types, with parameter NAMES
     * removed.
     *
     * <p>Names alone are not enough - `Marshal(dst string)` and `Marshal(b *Builder)` are
     * different methods, and matching on the name reported a type as implementing an
     * interface it had nothing to do with. Parameter names differ legitimately between an
     * interface and its implementation, so only the types are comparable.
     */
    private static @Nullable String methodSig(String text, List<Integer> starts,
                                              List<IElementType> types, List<String> texts,
                                              int nameIdx) {
        if (nameIdx + 1 >= types.size() || types.get(nameIdx + 1) != MoxieTokens.LPAREN) {
            return null;
        }
        int open = nameIdx + 1;
        int close = matching(types, open);
        if (close <= open) {
            return null;
        }
        String params = text.substring(starts.get(open) + 1, Math.min(starts.get(close), text.length()));
        String results = "";
        int after = close + 1;
        if (after < types.size() && types.get(after) == MoxieTokens.LPAREN) {
            int rclose = matching(types, after);
            if (rclose > after) {
                results = text.substring(starts.get(after) + 1,
                        Math.min(starts.get(rclose), text.length()));
            }
        } else if (after < types.size() && types.get(after) != MoxieTokens.LBRACE
                && types.get(after) != MoxieTokens.SEMI
                && !lineStart(text, starts, after)) {
            results = texts.get(after);
        }
        return texts.get(nameIdx) + "(" + typeList(params) + ")(" + typeList(results) + ")";
    }

    /** "dst string, w io.Writer" -> "string,io.Writer": drop each parameter's name. */
    private static String typeList(String raw) {
        if (raw == null) {
            return "";
        }
        List<String> items = new ArrayList<>();
        StringBuilder cur = new StringBuilder();
        int depth = 0;
        for (int i = 0; i < raw.length(); i++) {
            char c = raw.charAt(i);
            if (c == '[' || c == '(' || c == '{') {
                depth++;
            } else if (c == ']' || c == ')' || c == '}') {
                depth--;
            }
            if (c == ',' && depth == 0) {
                items.add(typeOnly(cur.toString()));
                cur.setLength(0);
                continue;
            }
            cur.append(c);
        }
        if (cur.toString().trim().length() > 0) {
            items.add(typeOnly(cur.toString()));
        }
        List<String> kept = new ArrayList<>();
        for (String item : items) {
            if (!item.isEmpty()) {
                kept.add(item);
            }
        }
        return String.join(",", kept);
    }

    /** One parameter's type, with the parameter's name removed when there is one. */
    private static String typeOnly(String item) {
        String t = item.trim().replaceAll("\\s+", " ");
        if (t.isEmpty()) {
            return "";
        }
        // A type that starts with a bracket, star, or map/func/chan keyword has no name.
        char c = t.charAt(0);
        if (c == '[' || c == '*' || c == '&' || t.startsWith("map[") || t.startsWith("func(")
                || t.startsWith("chan ") || t.startsWith("interface{") || t.startsWith("struct{")) {
            return t;
        }
        int space = t.indexOf(' ');
        if (space < 0) {
            return t;
        }
        String rest = t.substring(space + 1).trim();
        return rest.isEmpty() ? t : rest;
    }

    private static String dirOf(String path) {
        int slash = path == null ? -1 : path.lastIndexOf('/');
        return slash > 0 ? path.substring(0, slash) : "";
    }

    private static void recordMethod(String path, String typeName, String method) {
        pkgTypeMethods.computeIfAbsent(dirOf(path), x -> new ConcurrentHashMap<>())
                .computeIfAbsent(typeName, x -> ConcurrentHashMap.newKeySet())
                .add(method);
    }
    /** Type names whose underlying type is a function. */
    private static final Set<String> funcTypes = java.util.concurrent.ConcurrentHashMap.newKeySet();
    /** Package-scope bindings and their declared type, where one is written. */
    private static final Map<String, String> varTypes = new ConcurrentHashMap<>();
    /** Package directories keyed by their own name, built on first use. */
    private volatile Map<String, String> qualifierIndex;

    public static MoxieSourceIndex getInstance(Project project) {
        return project.getService(MoxieSourceIndex.class);
    }

    public MoxieSourceIndex(Project project) {
        this.project = project;
        subscribe(project);
    }

    /** For tests: no project, no change subscription. */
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

    /** Declarations in one package directory, scanned on first use. */
    public Map<String, MoxieDecl> decls(String dir) {
        Map<String, MoxieDecl> known = byDir.get(dir);
        if (known != null) {
            return known;
        }
        if (dir == null) {
            return java.util.Collections.emptyMap();
        }
        // Scanned on the calling thread. A package directory is tens of files, so the scan is a
        // few milliseconds - and answering "no declarations" while a background scan runs is
        // exactly the inconsistency the user sees: the same click works the second time.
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


    /** A pass is needed to paint what the scan just learned. */
    private void restartDaemon() {
        if (project == null) {
            return;
        }
        com.intellij.openapi.application.ApplicationManager.getApplication().invokeLater(() -> {
            com.intellij.codeInsight.daemon.DaemonCodeAnalyzer analyzer =
                    com.intellij.codeInsight.daemon.DaemonCodeAnalyzer.getInstance(project);
            if (analyzer != null) {
                analyzer.restart();
            }
        });
    }


    /** One declaration by name in a directory, or null. */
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

    private List<String> roots() {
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
        // The IDE process usually has none of the toolchain's environment, so the
        // project's own location is the only hint about where the tree lives: walk up
        // from it, which reaches sibling checkouts (moxie, morly, nostr) and the
        // toolchain itself.
        if (project != null && project.getBasePath() != null) {
            File dir = new File(project.getBasePath());
            for (int i = 0; i < 4 && dir != null; i++) {
                // Only a directory that looks like a Moxie tree: without this the walk
                // climbs into $HOME and indexes every source file on the machine.
                if (isTree(dir)) {
                    roots.add(dir.getPath());
                }
                // A sibling checkout: the toolchain usually sits beside the project
                // that uses it (`~/moxie/git.smesh.lol/moxie` next to morly).
                File[] siblings = dir.listFiles();
                if (siblings != null) {
                    int added = 0;
                    for (File sibling : siblings) {
                        if (added < 30 && sibling.isDirectory() && isTree(sibling)) {
                            roots.add(sibling.getPath());
                            added++;
                        }
                    }
                }
                dir = dir.getParentFile();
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

    /**
     * The text this index should read for a file: the editor's document when one is open,
     * because that is the text the user is looking at and it may not be saved yet. Reading the
     * disk instead makes a symbol invisible for as long as the file is unsaved, which reads as
     * navigation that works sometimes.
     */
    private static String read(File f) {
        VirtualFile vf = LocalFileSystem.getInstance().findFileByPath(f.getPath());
        if (vf != null) {
            Document doc = FileDocumentManager.getInstance().getDocument(vf);
            if (doc != null) {
                return doc.getText();
            }
            try {
                return new String(vf.contentsToByteArray(), java.nio.charset.StandardCharsets.UTF_8);
            } catch (java.io.IOException ignored) {
                // fall through to the disk copy
            }
        }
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
                            pkgTypeDecls.computeIfAbsent(dirOf(path), x -> new ConcurrentHashMap<>())
                                    .put(texts.get(j), new MoxieDecl(MoxieDecl.Kind.TYPE, path, starts.get(j)));
                            recordTypeShape(text, types, starts, texts, path, texts.get(j), j);
                        }
                    }
                    i = end + 1;
                    continue;
                }
                if (types.get(i + 1) == MoxieTokens.IDENTIFIER) {
                    into.put(texts.get(i + 1), new MoxieDecl(MoxieDecl.Kind.TYPE, path, starts.get(i + 1)));
                    pkgTypeDecls.computeIfAbsent(dirOf(path), x -> new ConcurrentHashMap<>())
                            .put(texts.get(i + 1), new MoxieDecl(MoxieDecl.Kind.TYPE, path, starts.get(i + 1)));
                    recordTypeShape(text, types, starts, texts, path, texts.get(i + 1), i + 1);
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
                String recvType = null;
                if (types.get(j) == MoxieTokens.LPAREN) {
                    int close = matching(types, j);
                    // The receiver's type is the last identifier before the ')', which is
                    // `G` in `(g *G)` and `G` in `(G)`.
                    for (int m = j + 1; m < close; m++) {
                        if (types.get(m) == MoxieTokens.IDENTIFIER) {
                            recvType = texts.get(m);
                        }
                    }
                    j = close + 1;
                }
                if (j < n && types.get(j) == MoxieTokens.IDENTIFIER) {
                    into.put(texts.get(j), new MoxieDecl(MoxieDecl.Kind.FUNC, path, starts.get(j)));
                    if (recvType != null) {
                        String sig = methodSig(text, starts, types, texts, j);
                        recordMethod(path, recvType, sig == null ? texts.get(j) : sig);
                    }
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
                    if (j < n && types.get(j) == MoxieTokens.IDENTIFIER && j + 0 < n) {
                        varTypes.putIfAbsent(texts.get(names.get(0)), texts.get(j));
                    } else if (j < n && types.get(j) == MoxieTokens.ASSIGN) {
                        // `Main = &Logger{}` names its type in the literal, not in the
                        // declaration, and that is how a package binding is written here.
                        int k = j + 1;
                        while (k < n && (types.get(k) == MoxieTokens.AND || types.get(k) == MoxieTokens.MUL)) {
                            k++;
                        }
                        if (k + 1 < n && types.get(k) == MoxieTokens.IDENTIFIER
                                && (types.get(k + 1) == MoxieTokens.LBRACE
                                    || types.get(k + 1) == MoxieTokens.LPAREN)) {
                            varTypes.putIfAbsent(texts.get(names.get(0)), texts.get(k));
                        }
                    }
                }
                i = Math.max(j, i + 1);
                continue;
            }
            i++;
        }
    }

    /**
     * Records what a declared type's body says: a struct's field names and their
     * types, or that the type is a function. Field type is what decides whether
     * `l.F.Chk` names a function: `Chk` is a field of `LevelPrinter` whose type is
     * the function type `Chk`, while `F` is a field whose type is a struct.
     */
    private static void recordTypeShape(String text, java.util.List<IElementType> types,
                                        java.util.List<Integer> starts,
                                        java.util.List<String> texts, String path,
                                        String typeName, int name) {
        int n = types.size();
        if (name + 1 >= n) {
            return;
        }
        IElementType after = types.get(name + 1);
        if (after == MoxieTokens.FUNC) {
            funcTypes.add(typeName);
            return;
        }
        // Interfaces have a body worth reading too: their methods are the other half of the
        // implements relation. This returned for anything that was not a struct, which is why
        // the interface tables stayed empty and no gutter mark could ever be computed.
        if (after != MoxieTokens.STRUCT && after != MoxieTokens.INTERFACE) {
            return;
        }
        int brace = -1;
        for (int k = name + 2; k < n; k++) {
            if (types.get(k) == MoxieTokens.LBRACE) {
                brace = k;
                break;
            }
            if (types.get(k) == MoxieTokens.SEMI) {
                return;
            }
        }
        if (brace < 0) {
            return;
        }
        int end = matching(types, brace);
        boolean iface = false;
        for (int q = name + 1; q < brace; q++) {
            if (types.get(q) == MoxieTokens.INTERFACE) {
                iface = true;
                break;
            }
        }
        Map<String, String> fields = new HashMap<>();
        int k = brace + 1;
        while (k < end) {
            java.util.List<String> names = new java.util.ArrayList<>();
            java.util.List<Integer> nameAt = new java.util.ArrayList<>();
            while (k < end && types.get(k) == MoxieTokens.IDENTIFIER) {
                names.add(texts.get(k));
                nameAt.add(k);
                k++;
                if (k < end && types.get(k) == MoxieTokens.COMMA) {
                    k++;
                    continue;
                }
                break;
            }
            if (names.isEmpty()) {
                k++;
                continue;
            }
            String fieldType = null;
            while (k < end && types.get(k) != MoxieTokens.SEMI) {
                // A field ends at a newline: the lexer emits no SEMI inside a struct body, so
                // without this the type of `ID, Pubkey []byte` ran on into the next field and
                // every following field's type was shifted by one - `CreatedAt int64` recorded
                // its type as the NEXT field's name.
                if (k > brace + 1 && lineStart(text, starts, k)) {
                    break;
                }
                // A builtin type name is its own token (`[]byte`, `string`, `error`), not an
                // IDENTIFIER, so asking only for identifiers skipped it and took the next
                // field's name as the type.
                if (fieldType == null && (types.get(k) == MoxieTokens.IDENTIFIER
                        || MoxieTokens.BUILTINS.containsKey(texts.get(k)))) {
                    fieldType = texts.get(k);
                } else if (fieldType == null && types.get(k) == MoxieTokens.FUNC) {
                    fieldType = "func";
                }
                k++;
            }
            if (fieldType == null && names.size() == 1) {
                // An embedded field: the name is the type.
                fieldType = names.get(0);
            }
            if (iface) {
                Set<String> methods = pkgInterfaceMethods
                        .computeIfAbsent(dirOf(path), x -> new ConcurrentHashMap<>())
                        .computeIfAbsent(typeName, x -> ConcurrentHashMap.newKeySet());
                // A method is a name followed by '('; an embedded interface is a name with
                // nothing after it. Both arrive as one "field", and the parenthesis is what
                // separates them.
                for (int q = 0; q < names.size(); q++) {
                    int at2 = nameAt.get(q);
                    boolean isMethod = at2 + 1 < n && types.get(at2 + 1) == MoxieTokens.LPAREN;
                    if (isMethod) {
                        String sig = methodSig(text, starts, types, texts, at2);
                        String key = sig == null ? names.get(q) : sig;
                        methods.add(key);
                        // Where the method itself is declared: a mark on `E.Marshal` should
                        // land on `Marshal(dst string)` in the interface, not on the
                        // interface's name. The type declaration is the wrong end of it.
                        pkgIfaceMethodDecls
                                .computeIfAbsent(dirOf(path), x -> new ConcurrentHashMap<>())
                                .computeIfAbsent(typeName, x -> new ConcurrentHashMap<>())
                                .put(key, new MoxieDecl(MoxieDecl.Kind.BINDING, path,
                                        starts.get(at2)));
                    } else {
                        pkgInterfaceEmbeds
                                .computeIfAbsent(dirOf(path), x -> new ConcurrentHashMap<>())
                                .computeIfAbsent(typeName, x -> ConcurrentHashMap.newKeySet())
                                .add(names.get(q));
                    }
                }
                if (k < end && types.get(k) == MoxieTokens.SEMI) {
                    k++;
                }
                continue;
            }
            if (fieldType != null) {
                Map<String, MoxieDecl> decls = structFieldDecls.computeIfAbsent(
                        typeName, x -> new ConcurrentHashMap<>());
                for (int q = 0; q < names.size(); q++) {
                    String nm = names.get(q);
                    fields.put(nm, fieldType);
                    if (path != null && q < nameAt.size()) {
                        decls.put(nm, new MoxieDecl(MoxieDecl.Kind.BINDING, path, starts.get(nameAt.get(q))));
                    }
                }
            }
            if (k < end && types.get(k) == MoxieTokens.SEMI) {
                k++;
            }
        }
        if (!fields.isEmpty()) {
            structFields.put(typeName, fields);
        }
    }

    /** Method names declared with a receiver of this type in this package. */
    public Set<String> methodNamesOf(String dir, String typeName) {
        Map<String, Set<String>> pkg = pkgTypeMethods.get(dir);
        Set<String> direct = pkg == null ? null : pkg.get(typeName);
        return direct == null ? Set.of() : direct;
    }

    /** Method names an interface requires, embedded interfaces included. */
    public Set<String> interfaceMethodNames(String dir, String typeName) {
        Set<String> out = ConcurrentHashMap.newKeySet();
        collectInterfaceMethods(dir, typeName, out, ConcurrentHashMap.newKeySet());
        return out;
    }

    private void collectInterfaceMethods(String dir, String typeName, Set<String> out,
                                         Set<String> visited) {
        if (typeName == null || !visited.add(dir + "#" + typeName)) {
            return;
        }
        Map<String, Set<String>> methods = pkgInterfaceMethods.get(dir);
        Set<String> direct = methods == null ? null : methods.get(typeName);
        if (direct != null) {
            out.addAll(direct);
        }
        Map<String, Set<String>> embeds = pkgInterfaceEmbeds.get(dir);
        Set<String> embedded = embeds == null ? null : embeds.get(typeName);
        if (embedded == null) {
            return;
        }
        for (String e : embedded) {
            String bare = e;
            while (bare.startsWith("*") || bare.startsWith("&")) {
                bare = bare.substring(1);
            }
            if (pkgInterfaceMethods.get(dir) != null
                    && pkgInterfaceMethods.get(dir).containsKey(bare)) {
                collectInterfaceMethods(dir, bare, out, visited);
                continue;
            }
            for (String other : pkgInterfaceMethods.keySet()) {
                if (pkgInterfaceMethods.get(other).containsKey(bare)) {
                    collectInterfaceMethods(other, bare, out, visited);
                }
            }
        }
    }

    /**
     * Interfaces whose methods this type has, in any package.
     *
     * <p>Keyed by package because a type NAME is not a type: `G` in one package and `G`
     * in another are unrelated, and a first version keyed by name alone reported `G` as
     * implementing every interface whose method names some other `G` happened to share.
     */
    public List<MoxieDecl> interfacesOf(String dir, String typeName) {
        Set<String> have = methodNamesOf(dir, typeName);
        List<MoxieDecl> out = new ArrayList<>();
        if (have.isEmpty()) {
            return out;
        }
        for (String ifaceDir : pkgInterfaceMethods.keySet()) {
            for (String iface : pkgInterfaceMethods.get(ifaceDir).keySet()) {
                Set<String> want = interfaceMethodNames(ifaceDir, iface);
                if (!want.isEmpty() && have.containsAll(want)) {
                    MoxieDecl decl = typeDeclOf(ifaceDir, iface);
                    if (decl != null) {
                        out.add(decl);
                    }
                }
            }
        }
        return out;
    }

    /** Types in any package whose methods cover this interface. */
    public List<MoxieDecl> implementorsOf(String dir, String typeName) {
        Set<String> want = interfaceMethodNames(dir, typeName);
        List<MoxieDecl> out = new ArrayList<>();
        if (want.isEmpty()) {
            return out;
        }
        for (String pkg : pkgTypeMethods.keySet()) {
            for (String other : pkgTypeMethods.get(pkg).keySet()) {
                if (methodNamesOf(pkg, other).containsAll(want)) {
                    MoxieDecl decl = typeDeclOf(pkg, other);
                    if (decl != null) {
                        out.add(decl);
                    }
                }
            }
        }
        return out;
    }

    /**
     * Interfaces this type satisfies that declare {@code method}.
     *
     * <p>A method's mark must answer "which interface does THIS method fulfil", not "which
     * interfaces anywhere have a method of this name": `Envelope` requires `Marshal`, but a
     * type with only `Marshal` and `Unmarshal` implements `JSON` and nothing else.
     */
    public List<MoxieDecl> interfacesOfDeclaring(String dir, String typeName, String method) {
        Set<String> have = methodNamesOf(dir, typeName);
        List<MoxieDecl> out = new ArrayList<>();
        if (have.isEmpty()) {
            return out;
        }
        for (String ifaceDir : pkgInterfaceMethods.keySet()) {
            for (String iface : pkgInterfaceMethods.get(ifaceDir).keySet()) {
                Set<String> want = interfaceMethodNames(ifaceDir, iface);
                if (want.isEmpty() || !declaresMethod(want, method) || !have.containsAll(want)) {
                    continue;
                }
                MoxieDecl decl = typeDeclOf(ifaceDir, iface);
                if (decl != null) {
                    out.add(decl);
                }
            }
        }
        return out;
    }

    /**
     * The declarations of the interface methods this type's {@code method} satisfies.
     *
     * <p>Distinct from {@link #interfacesOfDeclaring}, which answers with the interface
     * types: a gutter mark on a method should navigate to the method it fulfils.
     */
    public List<MoxieDecl> methodDeclsSatisfiedBy(String dir, String typeName, String method) {
        Set<String> have = methodNamesOf(dir, typeName);
        List<MoxieDecl> out = new ArrayList<>();
        if (have.isEmpty()) {
            return out;
        }
        for (String ifaceDir : pkgInterfaceMethods.keySet()) {
            for (String iface : pkgInterfaceMethods.get(ifaceDir).keySet()) {
                Set<String> want = interfaceMethodNames(ifaceDir, iface);
                if (want.isEmpty() || !declaresMethod(want, method) || !have.containsAll(want)) {
                    continue;
                }
                Map<String, MoxieDecl> decls = pkgIfaceMethodDecls.get(ifaceDir) == null
                        ? null : pkgIfaceMethodDecls.get(ifaceDir).get(iface);
                if (decls == null) {
                    continue;
                }
                for (String sig : want) {
                    MoxieDecl decl = decls.get(sig);
                    if (decl != null && sig.startsWith(method + "(") && !out.contains(decl)) {
                        out.add(decl);
                    }
                }
            }
        }
        return out;
    }

    /** True when the signature set has a method of this name, whatever its parameters. */
    public static boolean declaresMethod(Set<String> signatures, String methodName) {
        for (String sig : signatures) {
            if (sig.startsWith(methodName + "(")) {
                return true;
            }
        }
        return false;
    }

    /** Where a type is declared, or null. */
    public @Nullable MoxieDecl typeDeclOf(String dir, String typeName) {
        Map<String, MoxieDecl> pkg = pkgTypeDecls.get(dir);
        return pkg == null ? null : pkg.get(typeName);
    }

    /** Where a struct field is declared, or null when the struct or the field is unknown. */
    public @Nullable MoxieDecl fieldDecl(String structType, String field) {
        if (structType == null || field == null) {
            return null;
        }
        String bare = structType;
        while (bare.startsWith("*") || bare.startsWith("&")) {
            bare = bare.substring(1);
        }
        Map<String, MoxieDecl> decls = structFieldDecls.get(bare);
        return decls == null ? null : decls.get(field);
    }

    /** The declared type of a struct field, or null. */
    public @Nullable String fieldType(String structType, String field) {
        if (structType == null || field == null) {
            return null;
        }
        Map<String, String> fields = structFields.get(structType);
        return fields == null ? null : fields.get(field);
    }

    /** True when the named type's underlying type is a function. */
    public boolean isFuncType(String type) {
        return type != null && (type.equals("func") || funcTypes.contains(type));
    }

    /** The declared type of a package-scope binding, or null. */
    public @Nullable String varType(String name) {
        return name == null ? null : varTypes.get(name);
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
        return qualifierDirs().get(name);
    }

    /**
     * The package-name table, or an empty map while the walk runs. The walk touches
     * thousands of directories, so it never runs on the annotator thread: the
     * annotator asks, gets nothing, paints with its syntactic rules, and a later
     * pass has the table.
     */
    /** Builds the package-name table; called from the startup activity. */
    public void warmUp() {
        if (!building.compareAndSet(false, true)) {
            return;
        }
        com.intellij.openapi.application.ApplicationManager.getApplication().executeOnPooledThread(() -> {
            long started = System.currentTimeMillis();
            Map<String, String> built = new HashMap<>();
            visited = 0;
            for (String root : roots()) {
                for (String sub : new String[]{"/src", "/pkg", ""}) {
                    walk(new File(root + sub), built, 0);
                }
            }
            qualifierIndex = built;
            TRACKER.bump();
            com.intellij.openapi.application.ApplicationManager.getApplication().invokeLater(() -> {
                if (project != null) {
                    com.intellij.codeInsight.daemon.DaemonCodeAnalyzer analyzer =
                            com.intellij.codeInsight.daemon.DaemonCodeAnalyzer.getInstance(project);
                    if (analyzer != null) {
                        analyzer.restart();
                    }
                }
            });
        });
    }

    private final java.util.concurrent.atomic.AtomicBoolean building =
            new java.util.concurrent.atomic.AtomicBoolean();

    private Map<String, String> qualifierDirs() {
        Map<String, String> known = qualifierIndex;
        if (known == null) {
            warmUp();
            return java.util.Collections.emptyMap();
        }
        return known;
    }
    private static boolean isTree(File dir) {
        return new File(dir, "src").isDirectory() || new File(dir, "MANIFEST").isFile();
    }

    /** Guards the walk: a root that is far too large is abandoned, not indexed. */
    private static final int MAX_DIRS = 2000;

    /** Directories visited by one walk; the cap that keeps a large root bounded. */
    private int visited;

    private void walk(File dir, Map<String, String> into, int depth) {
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
        // Count VISITS, not hits: a tree with no .mx files until its leaves would
        // otherwise never reach the cap and the walk would run over a whole home
        // directory. That is what stalled the builder and left every qualifier null.
        if (++visited > MAX_DIRS * 10) {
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
            // Read the files here, not only their directory name. The implements relation is
            // project-wide - `event.E` implements `codec.JSON`, and neither package is the
            // other's neighbour - so the method and interface tables have to be filled before
            // any marker is computed. The walk already visits every package once; scanning
            // there costs one pass at startup and nothing per keystroke.
            Map<String, MoxieDecl> throwaway = new HashMap<>();
            for (File f : files) {
                if (!f.getName().endsWith(".mx")) {
                    continue;
                }
                try {
                    scan(f.getPath(), new String(java.nio.file.Files.readAllBytes(f.toPath())),
                            throwaway);
                } catch (java.io.IOException ignored) {
                    // An unreadable file is skipped here; the per-directory scan reports it.
                }
            }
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
