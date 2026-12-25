package dev.moxie.ij;

import com.intellij.openapi.application.ApplicationManager;
import com.intellij.openapi.command.WriteCommandAction;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.util.TextRange;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.psi.PsiDocumentManager;
import com.intellij.psi.PsiFile;
import com.intellij.psi.codeStyle.ExternalFormatProcessor;
import org.jetbrains.annotations.NotNull;

/**
 * Makes the platform's own Reformat Code action (Ctrl+Alt+L, Code > Reformat
 * Code) run moxiefmt for .mx files.
 *
 * <p>The plugin used to offer its own action and a FormattingModelBuilder was
 * deliberately not implemented, because the layout rules live in moxiefmt. The
 * consequence was that "Reformat Code" - the thing everybody presses - did
 * nothing for Moxie, and the custom action's Ctrl+Alt+L collided with the
 * platform one. This is the platform's hook for exactly this case: a file type
 * whose formatter is an external program.
 */
public final class MoxieExternalFormatProcessor implements ExternalFormatProcessor {
    @Override
    public boolean activeForFile(@NotNull PsiFile file) {
        VirtualFile vf = file.getVirtualFile();
        return vf != null && "mx".equalsIgnoreCase(vf.getExtension()) && MoxieReformat.available();
    }

    @Override
    public @NotNull TextRange format(@NotNull PsiFile file, @NotNull TextRange range,
                                     boolean canChangeWhitespace, boolean formattingRange,
                                     boolean isLiteral, int changesAffectLineFeed) {
        Project project = file.getProject();
        Document doc = PsiDocumentManager.getInstance(project).getDocument(file);
        if (doc == null) {
            return TextRange.EMPTY_RANGE;
        }
        String before = doc.getText();
        // moxiefmt formats whole files; a range reformat is served by formatting
        // the file and returning the whole document as the affected range.
        String after = MoxieReformat.reformat(before);
        if (after == null || after.equals(before)) {
            return TextRange.EMPTY_RANGE;
        }
        Runnable apply = () -> {
            // Replace the range rather than setText: the platform tracks the
            // change, and the postponed reformatting work has to be flushed
            // before the commit or the PSI is committed against a document that
            // has already moved on ("commitDocument() left PSI inconsistent").
            doc.replaceString(0, doc.getTextLength(), after);
            PsiDocumentManager manager = PsiDocumentManager.getInstance(project);
            manager.doPostponedOperationsAndUnblockDocument(doc);
            manager.commitDocument(doc);
        };
        if (ApplicationManager.getApplication().isWriteAccessAllowed()) {
            apply.run();
        } else {
            WriteCommandAction.runWriteCommandAction(project, "Reformat Moxie File", null, apply, file);
        }
        return new TextRange(0, doc.getTextLength());
    }

    @Override
    public String indent(@NotNull PsiFile file, int changesAffectLineFeed) {
        // No fragment indentation: the tool only knows whole files, and a
        // guess here would fight the next format.
        return "";
    }

    @Override
    public @NotNull String getId() {
        return "Moxie";
    }
}
