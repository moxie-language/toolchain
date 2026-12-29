package dev.moxie.ij.index;

import com.intellij.openapi.application.ReadAction;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.editor.Editor;
import com.intellij.openapi.fileEditor.OpenFileDescriptor;
import com.intellij.openapi.progress.ProgressIndicator;
import com.intellij.openapi.progress.ProgressManager;
import com.intellij.openapi.progress.Task;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.project.ProjectUtil;
import com.intellij.openapi.ui.popup.JBPopupFactory;
import com.intellij.openapi.vfs.VfsUtilCore;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiFile;
import com.intellij.psi.PsiManager;
import dev.moxie.ij.tool.MoxieSymbols;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;

/**
 * Every place a name means one declaration, with the compiler deciding which occurrences count.
 *
 * <p>This is what rename and find-usages share. `mxtogo symbols` reports, for every identifier, the
 * declaration it resolves to, so a use of a same-named variable in another function is not a usage
 * of this one. The per-file maps are built on demand and the search waits for them, because a
 * partial list is a wrong answer rather than a fast one.
 */
public final class MoxieUsages {

    /** One occurrence: its file and the offset of the name in it. */
    public static final class Site {
        public final PsiFile file;
        public final int start;

        Site(PsiFile file, int start) {
            this.file = file;
            this.start = start;
        }
    }

    /** The occurrences found, how many files were examined, and which could not be resolved. */
    public static final class Result {
        public final List<Site> sites;
        public final int scanned;
        public final List<String> unresolved;

        Result(List<Site> sites, int scanned, List<String> unresolved) {
            this.sites = sites;
            this.scanned = scanned;
            this.unresolved = unresolved;
        }
    }

    private MoxieUsages() {
    }

    /**
     * Collects every occurrence of name that resolves to decl, waiting for each file's map.
     *
     * <p>Files that cannot be resolved are collected into unresolved: their uses are unknown, so a
     * caller that needs a complete list must say so rather than present what it has.
     */
    public static @NotNull Result collect(
            @NotNull Project project,
            @NotNull String name,
            @NotNull MoxieSymbols.Sym decl) {
        List<String> unresolved = new ArrayList<>();
        List<PsiFile> candidates = new ArrayList<>();
        ReadAction.run(() -> {
            LinkedHashSet<VirtualFile> roots = new LinkedHashSet<>();
            com.intellij.openapi.roots.ProjectFileIndex index =
                    com.intellij.openapi.roots.ProjectFileIndex.getInstance(project);
            index.iterateContent(fileOrDir -> {
                if (fileOrDir.isDirectory()) {
                    VirtualFile contentRoot = index.getContentRootForFile(fileOrDir);
                    if (contentRoot != null) {
                        roots.add(contentRoot);
                    }
                }
                return true;
            });
            VirtualFile guessed = ProjectUtil.guessProjectDir(project);
            if (guessed != null) {
                roots.add(guessed);
            }
            for (VirtualFile root : roots) {
                VfsUtilCore.iterateChildrenRecursively(root, null, fileOrDir -> {
                    if (!fileOrDir.isDirectory() && fileOrDir.getName().endsWith(".mx")) {
                        PsiFile file = PsiManager.getInstance(project).findFile(fileOrDir);
                        if (file != null && file.getText().contains(name)) {
                            candidates.add(file);
                        }
                    }
                    return true;
                });
            }
        });
        List<Site> sites = new ArrayList<>();
        ProgressManager.getInstance().run(new Task.Modal(project,
                "Resolving Moxie symbols for " + name, true) {
            @Override
            public void run(@NotNull ProgressIndicator indicator) {
                indicator.setIndeterminate(false);
                int done = 0;
                for (PsiFile file : candidates) {
                    if (indicator.isCanceled()) {
                        throw new com.intellij.openapi.progress.ProcessCanceledException();
                    }
                    indicator.setFraction((double) done / candidates.size());
                    indicator.setText2(file.getName());
                    if (!MoxieSymbols.buildNow(project, file)) {
                        unresolved.add(file.getName());
                        done++;
                        continue;
                    }
                    Document doc = ReadAction.compute(
                            () -> PsiDocumentManager.getInstance(project).getDocument(file));
                    if (doc != null) {
                        for (int line : MoxieSymbols.useLines(file, name, decl.declPath(), decl.declLine())) {
                            for (int at : occurrencesOn(doc, line, name)) {
                                sites.add(new Site(file, at));
                            }
                        }
                    }
                    done++;
                }
                indicator.setFraction(1.0);
            }
        });
        return new Result(sites, candidates.size(), unresolved);
    }

    /** The offsets of name on a 1-based line, matched on identifier boundaries. */
    public static @NotNull List<Integer> occurrencesOn(
            @NotNull Document doc, int line, @NotNull String name) {
        List<Integer> out = new ArrayList<>();
        if (line < 1 || line > doc.getLineCount()) {
            return out;
        }
        int start = doc.getLineStartOffset(line - 1);
        int end = doc.getLineEndOffset(line - 1);
        String text = doc.getText(new com.intellij.openapi.util.TextRange(start, end));
        for (int i = text.indexOf(name); i >= 0; i = text.indexOf(name, i + 1)) {
            int after = i + name.length();
            boolean leftOk = i == 0 || !isIdent(text.charAt(i - 1));
            boolean rightOk = after >= text.length() || !isIdent(text.charAt(after));
            if (leftOk && rightOk) {
                out.add(start + i);
            }
        }
        return out;
    }

    private static boolean isIdent(char c) {
        return Character.isLetterOrDigit(c) || c == '_';
    }

    /**
     * Offers the usages of a declaration in a chooser, or says why there are none.
     *
     * <p>The chooser is the editor's own idiom for "several places, pick one" and needs no usage
     * view: a click opens the file at the name.
     */
    public static void showChooser(
            @NotNull Project project, @NotNull String name, @NotNull MoxieSymbols.Sym decl) {
        Result found = collect(project, name, decl);
        List<Site> sites = found.sites;
        List<String> unresolved = found.unresolved;
        if (!unresolved.isEmpty()) {
            com.intellij.openapi.ui.Messages.showErrorDialog(project,
                    "Usages of '" + name + "' are incomplete: " + unresolved.size()
                            + " file(s) could not be resolved (" + String.join(", ", unresolved) + ").",
                    "Usages of " + name);
            return;
        }
        if (sites.isEmpty()) {
            com.intellij.openapi.ui.Messages.showInfoMessage(project,
                    "No usages of '" + name + "' resolve to that declaration.", "Usages of " + name);
            return;
        }
        List<Item> items = new ArrayList<>();
        for (Site site : sites) {
            items.add(new Item(site, describe(project, site, name)));
        }
        JBPopupFactory.getInstance()
                .createPopupChooserBuilder(items)
                .setTitle("Usages of " + name + " (" + sites.size() + ")")
                .setItemChosenCallback(item -> {
                    VirtualFile vf = item.site.file.getVirtualFile();
                    if (vf == null) {
                        return;
                    }
                    new OpenFileDescriptor(project, vf, item.site.start).navigate(true);
                })
                .createPopup()
                .showInFocusCenter();
    }

    /** One row of the chooser: the site and the text that describes it. */
    private static final class Item {
        final Site site;
        final String label;

        Item(Site site, String label) {
            this.site = site;
            this.label = label;
        }

        @Override
        public String toString() {
            return label;
        }
    }

    /** "file.mx:23  the line, trimmed" for one usage. */
    private static @NotNull String describe(@NotNull Project project, @NotNull Site site, @NotNull String name) {
        PsiFile file = site.file;
        Document doc = PsiDocumentManager.getInstance(project).getDocument(file);
        int line = doc == null ? 0 : doc.getLineNumber(site.start) + 1;
        String text = "";
        if (doc != null && line > 0) {
            text = doc.getText(new com.intellij.openapi.util.TextRange(
                    doc.getLineStartOffset(line - 1), doc.getLineEndOffset(line - 1))).trim();
        }
        if (text.length() > 80) {
            text = text.substring(0, 77) + "...";
        }
        return file.getName() + ":" + line + "  " + text;
    }
}
