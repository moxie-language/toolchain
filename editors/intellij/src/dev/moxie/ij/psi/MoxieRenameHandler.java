package dev.moxie.ij.psi;

import com.intellij.openapi.command.WriteCommandAction;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.editor.Editor;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.ui.Messages;
import com.intellij.openapi.vfs.LocalFileSystem;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.refactoring.rename.RenameHandler;
import dev.moxie.ij.index.MoxieUsages;
import dev.moxie.ij.lexer.MoxieTokens;
import dev.moxie.ij.tool.MoxieSymbols;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Rename for Moxie identifiers, with the compiler deciding which occurrences are the same symbol.
 *
 * <p>The platform's own rename needs a PsiNamedElement and references, and neither reaches what the
 * parser produces here, so this handler does the work and asks `mxtogo symbols` for the answer. The
 * search is {@link MoxieUsages}, shared with the usage chooser: a rename and a "show me the usages"
 * must not be able to disagree about what one is.
 *
 * <p>It waits for the symbol maps before it edits. A rename that resolves only some uses leaves the
 * tree unbuildable and says nothing, which is worse than one that refuses.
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
        // A rename edits files, so it is confined to what the project owns. The compiler can name
        // a declaration in the stdlib or another checkout, and rewriting one of those from a
        // project that merely reads it is not a refactoring.
        VirtualFile declFile = LocalFileSystem.getInstance().findFileByPath(decl.declPath());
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
        MoxieUsages.Result found = MoxieUsages.collect(project, name, decl);
        if (!found.unresolved.isEmpty()) {
            Messages.showErrorDialog(project,
                    "Rename aborted: " + found.unresolved.size() + " of " + found.scanned
                            + " file(s) mentioning '" + name + "' could not be resolved ("
                            + String.join(", ", found.unresolved)
                            + "), so the usage list would be incomplete.",
                    "Rename " + name);
            return;
        }
        if (found.sites.isEmpty()) {
            Messages.showErrorDialog(project,
                    "No occurrences of '" + name + "' resolve to the declaration at "
                            + decl.declPath() + ":" + decl.declLine()
                            + ", across " + found.scanned + " file(s) that mention the name.",
                    "Rename " + name);
            return;
        }
        if (!confirm(project, name, newName, found.sites)) {
            return;
        }
        apply(project, name, newName, found.sites);
    }

    /** Resolves a name, building this file's map first if it has not been built yet. */
    private static @Nullable MoxieSymbols.Sym resolveOrWarm(
            @NotNull Project project, @NotNull PsiFile file, @NotNull PsiElement ident,
            @NotNull String name) {
        MoxieSymbols.Sym sym = MoxieSymbols.at(file, ident.getTextRange().getStartOffset(), name);
        if (sym != null) {
            return sym;
        }
        MoxieSymbols.buildNow(project, file);
        return MoxieSymbols.at(file, ident.getTextRange().getStartOffset(), name);
    }

    /**
     * Shows which files the rename will rewrite, and how many occurrences in each.
     *
     * <p>A rename that silently edits one file out of five is the failure this dialog exists to
     * make impossible to miss.
     */
    private static boolean confirm(
            @NotNull Project project, @NotNull String name, @NotNull String newName,
            @NotNull List<MoxieUsages.Site> sites) {
        Map<String, Integer> perFile = new LinkedHashMap<>();
        for (MoxieUsages.Site site : sites) {
            perFile.merge(site.file.getName(), 1, Integer::sum);
        }
        StringBuilder text = new StringBuilder();
        text.append("Rename '").append(name).append("' to '").append(newName).append("'?\n\n");
        text.append(sites.size()).append(" occurrence(s) in ").append(perFile.size())
                .append(" file(s):\n");
        for (Map.Entry<String, Integer> e : perFile.entrySet()) {
            text.append("  ").append(e.getKey()).append(" (").append(e.getValue()).append(")\n");
        }
        return Messages.showYesNoDialog(project, text.toString(), "Rename " + name, null) == Messages.YES;
    }

    private static void apply(
            @NotNull Project project, @NotNull String name, @NotNull String newName,
            @NotNull List<MoxieUsages.Site> sites) {
        WriteCommandAction.runWriteCommandAction(project, "Rename " + name, null, () -> {
            for (MoxieUsages.Site site : sites) {
                Document doc = PsiDocumentManager.getInstance(project).getDocument(site.file);
                if (doc == null) {
                    continue;
                }
                doc.replaceString(site.start, site.start + name.length(), newName);
            }
            PsiDocumentManager.getInstance(project).commitAllDocuments();
        });
    }

    /** The identifier at an offset, or the one a caret at its end sits on. */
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
                if (!Character.isLetterOrDigit(input.charAt(i)) && input.charAt(i) != '_') {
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
}
