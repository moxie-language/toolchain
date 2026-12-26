package dev.moxie.ij.highlight;

import com.intellij.lang.annotation.AnnotationHolder;
import com.intellij.lang.annotation.Annotator;
import com.intellij.lang.annotation.HighlightSeverity;
import com.intellij.openapi.vfs.LocalFileSystem;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.PsiManager;
import com.intellij.psi.tree.IElementType;
import com.intellij.psi.util.PsiTreeUtil;
import dev.moxie.ij.psi.MoxieElementTypes;
import dev.moxie.ij.run.MoxieSettings;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.io.File;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Set;

/**
 * Checks a compile-time interface assertion: {@code _ codec.Envelope = (*T)(nil)}.
 *
 * <p>The language makes the compiler verify it, but the IDE said nothing, so a
 * missing method only surfaced at the next build. This resolves both sides from
 * source and reports the methods the type does not have.
 *
 * <p>Resolution is deliberately conservative: the interface is found through the
 * file's own imports and the type through the directory it lives in, and every
 * lookup failure stays silent. A wrong squiggle costs more than a missing one,
 * so this only speaks when it has both sides.
 */
public final class MoxieInterfaceAssertion implements Annotator {
    @Override
    public void annotate(@NotNull PsiElement element, @NotNull AnnotationHolder holder) {
        if (element.getNode() == null
                || element.getNode().getElementType() != MoxieElementTypes.VALUE_SPEC) {
            return;
        }
        PsiElement name = directChild(element, MoxieElementTypes.NAME_DECL);
        if (name == null || !"_".equals(name.getText())) {
            return;
        }
        List<PsiElement> types = children(element, MoxieElementTypes.TYPE_EXPR);
        if (types.size() < 2) {
            return;
        }
        // types[0] is the declared interface, types[1] the type being converted.
        String iface = types.get(0).getText().trim();
        String impl = stripPointer(types.get(1).getText().trim());
        if (iface.isEmpty() || impl.isEmpty()) {
            return;
        }
        PsiFile file = element.getContainingFile();
        if (file == null) {
            return;
        }
        Set<String> want = interfaceMethods(file, iface);
        if (want == null || want.isEmpty()) {
            return;
        }
        Set<String> have = typeMethods(file, impl);
        if (have == null) {
            return;
        }
        List<String> missing = new ArrayList<>();
        for (String m : want) {
            if (!have.contains(m)) {
                missing.add(m);
            }
        }
        if (missing.isEmpty()) {
            return;
        }
        String text = impl + " has no " + String.join(", ", missing) + " for " + iface
                + ": the assertion does not hold";
        holder.newAnnotation(HighlightSeverity.ERROR, text).range(element).create();
    }

    /** Methods the named interface requires, embedded interfaces included. */
    private static @Nullable Set<String> interfaceMethods(PsiFile file, String iface) {
        String pkg = null;
        String typeName = iface;
        int dot = iface.lastIndexOf('.');
        if (dot > 0) {
            pkg = iface.substring(0, dot);
            typeName = iface.substring(dot + 1);
        }
        File dir;
        if (pkg == null) {
            // Same package: the directory this file lives in.
            VirtualFile vf = file.getVirtualFile();
            VirtualFile parent = vf == null ? null : vf.getParent();
            dir = parent == null ? null : new File(parent.getPath());
        } else {
            dir = importedPackageDir(file, pkg);
        }
        if (dir == null || !dir.isDirectory()) {
            return null;
        }
        Set<String> methods = new LinkedHashSet<>();
        collectInterface(file, dir, typeName, methods, new LinkedHashSet<>());
        return methods;
    }

    /**
     * Adds the methods of one interface, recursing into what it embeds.
     *
     * <p>An embedded field has no NAME_DECL - `JSON` and `io.Reader` are types, not
     * method names - and its methods are part of the interface, so a check that
     * stopped at the named fields would pass a type that is missing the embedded
     * interface's methods entirely. `visited` keeps a cycle from looping.
     */
    private static void collectInterface(PsiFile context, File dir, String typeName,
                                         Set<String> out, Set<String> visited) {
        String key = dir.getPath() + "#" + typeName;
        if (!visited.add(key)) {
            return;
        }
        for (PsiFile f : packageFiles(context, dir)) {
            for (PsiElement decl : PsiTreeUtil.findChildrenOfType(f, PsiElement.class)) {
                if (!isType(decl, MoxieElementTypes.TYPE_DECL)) {
                    continue;
                }
                if (!typeName.equals(nameOf(decl))) {
                    continue;
                }
                for (PsiElement field : PsiTreeUtil.findChildrenOfType(decl, PsiElement.class)) {
                    if (!isType(field, MoxieElementTypes.FIELD)) {
                        continue;
                    }
                    String m = nameOf(field);
                    if (m != null) {
                        out.add(m);
                    } else {
                        embed(f, field, out, visited);
                    }
                }
            }
        }
    }

    /** Follows one embedded field into the interface or type it names. */
    private static void embed(PsiFile context, PsiElement field, Set<String> out, Set<String> visited) {
        PsiElement type = directChild(field, MoxieElementTypes.TYPE_EXPR);
        if (type == null) {
            return;
        }
        String text = stripPointer(type.getText().trim());
        if (text.isEmpty()) {
            return;
        }
        int dot = text.lastIndexOf('.');
        if (dot < 0) {
            VirtualFile vf = context.getVirtualFile();
            VirtualFile parent = vf == null ? null : vf.getParent();
            if (parent != null) {
                collectInterface(context, new File(parent.getPath()), text, out, visited);
            }
            return;
        }
        File dir = importedPackageDir(context, text.substring(0, dot));
        if (dir != null) {
            collectInterface(context, dir, text.substring(dot + 1), out, visited);
        }
    }

    private static @Nullable String nameOf(PsiElement parent) {
        PsiElement n = directChild(parent, MoxieElementTypes.NAME_DECL);
        return n == null ? null : n.getText();
    }

    /** Method names the local type declares, or null when no file mentions it. */
    private static @Nullable Set<String> typeMethods(PsiFile file, String impl) {
        VirtualFile vf = file.getVirtualFile();
        if (vf == null || vf.getParent() == null) {
            return null;
        }
        File dir = new File(vf.getParent().getPath());
        Set<String> methods = new LinkedHashSet<>();
        boolean seen = false;
        for (PsiFile f : packageFiles(file, dir)) {
            for (PsiElement decl : PsiTreeUtil.findChildrenOfType(f, PsiElement.class)) {
                if (!isType(decl, MoxieElementTypes.FUNC_DECL)) {
                    continue;
                }
                PsiElement recv = directChild(decl, MoxieElementTypes.RECEIVER);
                if (recv == null || !receivesOn(recv.getText(), impl)) {
                    continue;
                }
                seen = true;
                PsiElement name = directChild(decl, MoxieElementTypes.NAME_DECL);
                if (name != null) {
                    methods.add(name.getText());
                }
            }
            for (PsiElement decl : PsiTreeUtil.findChildrenOfType(f, PsiElement.class)) {
                if (isType(decl, MoxieElementTypes.TYPE_DECL)) {
                    PsiElement n = directChild(decl, MoxieElementTypes.NAME_DECL);
                    if (n != null && impl.equals(n.getText())) {
                        seen = true;
                    }
                }
            }
        }
        return seen ? methods : null;
    }

    private static boolean receivesOn(String receiver, String type) {
        String r = receiver.trim();
        if (r.startsWith("(")) {
            r = r.substring(1);
        }
        if (r.endsWith(")")) {
            r = r.substring(0, r.length() - 1);
        }
        r = r.trim();
        // `t *T` or `t T`: the type is the last word.
        int sp = r.lastIndexOf(' ');
        String last = sp < 0 ? r : r.substring(sp + 1).trim();
        if (last.startsWith("*")) {
            last = last.substring(1);
        }
        return type.equals(last);
    }

    private static String stripPointer(String text) {
        String t = text.trim();
        while (t.startsWith("*") || t.startsWith("(")) {
            t = t.substring(1).trim();
        }
        while (t.endsWith(")")) {
            t = t.substring(0, t.length() - 1).trim();
        }
        return t;
    }

    /** Directory of the package an import prefix names, or null. */
    private static @Nullable File importedPackageDir(PsiFile file, String pkg) {
        String path = null;
        for (PsiElement spec : PsiTreeUtil.findChildrenOfType(file, PsiElement.class)) {
            if (!isType(spec, MoxieElementTypes.IMPORT_SPEC)) {
                continue;
            }
            String text = spec.getText().trim();
            String quoted = text.replace("\"", "").trim();
            int slash = quoted.lastIndexOf('/');
            String last = slash < 0 ? quoted : quoted.substring(slash + 1);
            if (last.equals(pkg)) {
                path = quoted;
                break;
            }
        }
        if (path == null) {
            return null;
        }
        List<File> bases = new ArrayList<>();
        for (String root : roots(file)) {
            bases.add(new File(root));
        }
        // A repository is usually checked out as <something>/<host>/<name>, and
        // the file being annotated sits inside one of those checkouts. Walking up
        // from it finds the directory that hosts the sibling the import names,
        // with no configuration: ~/moxie/git.smesh.lol/morly/... means
        // ~/moxie + git.smesh.lol/morly/... resolves.
        VirtualFile vf = file.getVirtualFile();
        File up = vf == null || vf.getParent() == null ? null : new File(vf.getParent().getPath());
        for (int i = 0; i < 6 && up != null; i++) {
            bases.add(up);
            up = up.getParentFile();
        }
        for (File base : bases) {
            File dir = new File(base, path);
            if (dir.isDirectory()) {
                return dir;
            }
        }
        return null;
    }

    private static List<String> roots(PsiFile file) {
        List<String> roots = new ArrayList<>();
        MoxieSettings.Settings s = MoxieSettings.getInstance().getState();
        if (s.moxieRoot != null && !s.moxieRoot.isBlank()) {
            roots.add(s.moxieRoot);
        }
        for (String env : new String[]{"MOXIEROOT", "MOXIEPATH"}) {
            String v = System.getenv(env);
            if (v != null && !v.isBlank()) {
                roots.add(v);
            }
        }
        return roots;
    }

    private static List<PsiFile> packageFiles(PsiFile context, File dir) {
        List<PsiFile> files = new ArrayList<>();
        File[] entries = dir.listFiles();
        if (entries == null) {
            return files;
        }
        PsiManager manager = PsiManager.getInstance(context.getProject());
        for (File f : entries) {
            if (!f.getName().endsWith(".mx")) {
                continue;
            }
            VirtualFile vf = LocalFileSystem.getInstance().findFileByPath(f.getPath());
            if (vf == null) {
                continue;
            }
            PsiFile p = manager.findFile(vf);
            if (p != null) {
                files.add(p);
            }
        }
        return files;
    }

    private static boolean isType(PsiElement element, IElementType type) {
        return element.getNode() != null && element.getNode().getElementType() == type;
    }

    private static @Nullable PsiElement directChild(PsiElement parent, IElementType type) {
        PsiElement c = parent.getFirstChild();
        while (c != null) {
            if (isType(c, type)) {
                return c;
            }
            c = c.getNextSibling();
        }
        return null;
    }

    private static List<PsiElement> children(PsiElement parent, IElementType type) {
        List<PsiElement> out = new ArrayList<>();
        PsiElement c = parent.getFirstChild();
        while (c != null) {
            if (isType(c, type)) {
                out.add(c);
            }
            c = c.getNextSibling();
        }
        return out;
    }
}
