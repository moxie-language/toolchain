package dev.moxie.ij.psi;

import com.intellij.openapi.command.WriteCommandAction;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.editor.Editor;
import com.intellij.openapi.progress.ProcessCanceledException;
import com.intellij.openapi.progress.ProgressIndicator;
import com.intellij.openapi.progress.ProgressManager;
import com.intellij.openapi.progress.Task;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.project.ProjectUtil;
import com.intellij.openapi.ui.Messages;
import com.intellij.openapi.vfs.VfsUtilCore;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.openapi.application.ReadAction;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.PsiManager;
import com.intellij.refactoring.rename.RenameHandler;
import dev.moxie.ij.lexer.MoxieTokens;
import dev.moxie.ij.tool.MoxieSymbols;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.util.ArrayList;
import java.util.List;

/**
 * Rename for Moxie identifiers, with the compiler as the oracle.
 *
 * <p>The platform's own rename path needs a PsiNamedElement and references, and neither reaches
 * what the parser produces here: F2 on an identifier has no element the refactoring engine will
 * take. This handler does the work directly and asks `mxtogo symbols` which occurrences are the
 * same symbol, so a local and a same-named field are not confused for one another.
 *
 * <p>It waits for the symbol maps before it edits. A rename that resolves only some uses is a
 * rename that leaves the tree unbuildable, which is worse than one that refuses.
 */
public final class MoxieRenameHandler implements RenameHandler {

    @Override
    public boolean isAvailableOnDataContext(@NotNull com.intellij.openapi.actionSystem.DataContext context) {
        Editor editor = com.intellij.openapi.actionSystem.CommonDataKeys.EDITOR.getData(context);
        PsiFile file = com.intellij.openapi.actionSystem.CommonDataKeys.PSI_FILE.getData(context);
        if (editor == null || file == null) {
            return false;
        }
        return identifierAt(file, editor.getCaretModel().getOffset()) != null;
    }

    @Override
    public void invoke(
            @NotNull Project project,
            PsiElement @NotNull [] elements,
            @NotNull com.intellij.openapi.actionSystem.DataContext context) {
        Editor editor = com.intellij.openapi.actionSystem.CommonDataKeys.EDITOR.getData(context);
        PsiFile file = com.intellij.openapi.actionSystem.CommonDataKeys.PSI_FILE.getData(context);
        if (editor != null && file != null) {
            rename(project, editor, file);
        }
    }

    @Override
    public void invoke(
            @NotNull Project project,
            Editor editor,
            PsiFile file,
            com.intellij.openapi.actionSystem.DataContext context) {
        rename(project, editor, file);
    }

    private static void rename(@NotNull Project project, @NotNull Editor editor, @NotNull PsiFile file) {
        PsiElement ident = identifierAt(file, editor.getCaretModel().getOffset());
        if (ident == null) {
            return;
        }
        String name = ident.getText();
        MoxieSymbols.Sym decl = resolveOrWarm(project, file, ident, name);
        if (decl == null) {
            Messages.showErrorDialog(project,
                    "The compiler did not say what '" + name + "' declares, so a rename could "
                            + "rewrite a different symbol with the same name. Fix the build first.",
                    "Rename " + name);
            return;
        }
        // A rename edits files, so it is confined to what the project owns. The compiler can
        // name a declaration in the stdlib or another checkout, and rewriting one of those from a
        // project that merely reads it is not a refactoring - it is an edit to someone else's
        // source, with no diff to review and no test to run here.
        VirtualFile declFile = com.intellij.openapi.vfs.LocalFileSystem.getInstance()
                .findFileByPath(decl.declPath());
        if (declFile == null
                || !com.intellij.openapi.roots.ProjectFileIndex.getInstance(project)
                        .isInContent(declFile)) {
            Messages.showErrorDialog(project,
                    "'" + name + "' is declared in " + decl.declPath()
                            + ", which this project does not contain. Renaming it would edit a "
                            + "file outside the project.",
                    "Rename " + name);
            return;
        }
        String newName = Messages.showInputDialog(project,
                "Rename '" + name + "' to:", "Rename", null, name, new NameValidator());
        if (newName == null || newName.equals(name)) {
            return;
        }
        List<Site> sites = collect(project, name, decl);
        if (!unresolved.isEmpty()) {
            Messages.showErrorDialog(project,
                    "Rename aborted: " + unresolved.size() + " of " + scanned
                            + " file(s) mentioning '" + name + "' could not be resolved ("
                            + String.join(", ", unresolved)
                            + "), so the usage list would be incomplete.",
                    "Rename " + name);
            return;
        }
        if (!confirm(project, name, newName, sites)) {
            return;
        }
        if (sites.isEmpty()) {
            Messages.showErrorDialog(project,
                    "No occurrences of '" + name + "' resolve to the declaration at "
                            + decl.declPath() + ":" + decl.declLine()
                            + ", across " + scanned + " file(s) that mention the name.",
                    "Rename " + name);
            return;
        }
        apply(project, name, newName, sites);
    }

    /** One occurrence: its file and the offset of the name in it. */
    private record Site(PsiFile file, int start) {
    }

    private static @Nullable MoxieSymbols.Sym resolveOrWarm(
            @NotNull Project project, @NotNull PsiFile file, @NotNull PsiElement ident, @NotNull String name) {
        MoxieSymbols.Sym sym = MoxieSymbols.at(file, ident.getTextRange().getStartOffset(), name);
        if (sym != null) {
            return sym;
        }
        MoxieSymbols.buildNow(project, file);
        return MoxieSymbols.at(file, ident.getTextRange().getStartOffset(), name);
    }

    /**
     * Every occurrence that resolves to this declaration, after every candidate file is built.
     */
    /** Files examined by the last collect, for the diagnostic when nothing matched. */
    private static int scanned;
    /** Files whose map could not be brought up to date, and whose uses are therefore unknown. */
    private static final List<String> unresolved = new ArrayList<>();

    private static @NotNull List<Site> collect(
            @NotNull Project project, @NotNull String name, @NotNull MoxieSymbols.Sym decl) {
        List<PsiFile> candidates = new ArrayList<>();
        // Every content root, not the guessed project directory: a Moxie tree is several packages
        // side by side, and a file outside the guessed root was invisible to the scan - so its
        // uses were never renamed.
        ReadAction.run(() -> {
            java.util.LinkedHashSet<VirtualFile> roots = new java.util.LinkedHashSet<>();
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
        scanned = candidates.size();
        unresolved.clear();
        List<Site> sites = new ArrayList<>();
        ProgressManager.getInstance().run(new Task.Modal(project,
                "Resolving Moxie symbols for " + name, true) {
            @Override
            public void run(@NotNull ProgressIndicator indicator) {
                indicator.setIndeterminate(false);
                int done = 0;
                for (PsiFile file : candidates) {
                    if (indicator.isCanceled()) {
                        throw new ProcessCanceledException();
                    }
                    indicator.setFraction((double) done / candidates.size());
                    indicator.setText2(file.getName());
                    if (!MoxieSymbols.buildNow(project, file)) {
                        // Its uses are unknown, so a rename cannot be complete: say so rather
                        // than present a usage list that is missing them.
                        unresolved.add(file.getName());
                        done++;
                        continue;
                    }
                    // Nothing on this thread may commit documents: the platform reserves that
                    // for the EDT, and asking for it here threw before a single site was
                    // recorded - which then read as "no occurrences".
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
        return sites;
    }

    /** The offsets of {@code name} on a 1-based line, matched on identifier boundaries. */
    private static @NotNull List<Integer> occurrencesOn(@NotNull Document doc, int line, @NotNull String name) {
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

    private static void apply(
            @NotNull Project project, @NotNull String name, @NotNull String newName, @NotNull List<Site> sites) {
        WriteCommandAction.runWriteCommandAction(project, "Rename " + name, null, () -> {
            for (Site site : sites) {
                Document doc = PsiDocumentManager.getInstance(project).getDocument(site.file());
                if (doc == null) {
                    continue;
                }
                doc.replaceString(site.start(), site.start() + name.length(), newName);
            }
            PsiDocumentManager.getInstance(project).commitAllDocuments();
        });
    }

    private static @Nullable PsiElement identifierAt(@NotNull PsiFile file, int offset) {
        PsiElement element = file.findElementAt(offset);
        if (element == null) {
            return null;
        }
        if (element.getNode() != null && element.getNode().getElementType() == MoxieTokens.IDENTIFIER) {
            return element;
        }
        PsiElement parent = element.getParent();
        if (parent != null && parent.getNode() != null
                && parent.getNode().getElementType() == MoxieTokens.IDENTIFIER) {
            return parent;
        }
        return null;
    }

    /** Accepted names: an identifier, and nothing else. */
    private static final class NameValidator implements com.intellij.openapi.ui.InputValidator {
        @Override
        public boolean checkInput(String input) {
            if (input.isEmpty()) {
                return false;
            }
            if (!Character.isLetter(input.charAt(0)) && input.charAt(0) != '_') {
                return false;
            }
            for (int i = 1; i < input.length(); i++) {
                if (!isIdent(input.charAt(i))) {
                    return false;
                }
            }
            return true;
        }

        @Override
        public boolean canClose(String input) {
            return checkInput(input);
        }
    }

    /**
     * Shows which files the rename will rewrite, and how many occurrences in each.
     *
     * <p>A rename that silently edits one file out of five is the failure this dialog exists to
     * make impossible to miss.
     */
    private static boolean confirm(
            @NotNull Project project, @NotNull String name, @NotNull String newName, @NotNull List<Site> sites) {
        java.util.LinkedHashMap<String, Integer> perFile = new java.util.LinkedHashMap<>();
        for (Site site : sites) {
            perFile.merge(site.file().getName(), 1, Integer::sum);
        }
        StringBuilder text = new StringBuilder();
        text.append("Rename '").append(name).append("' to '").append(newName).append("'?\n\n");
        text.append(sites.size()).append(" occurrence(s) in ").append(perFile.size()).append(" file(s):\n");
        for (java.util.Map.Entry<String, Integer> e : perFile.entrySet()) {
            text.append("  ").append(e.getKey()).append(" (").append(e.getValue()).append(")\n");
        }
        return Messages.showYesNoDialog(project, text.toString(), "Rename " + name, null) == Messages.YES;
    }
}
