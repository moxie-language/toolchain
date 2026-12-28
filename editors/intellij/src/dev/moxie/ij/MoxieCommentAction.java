package dev.moxie.ij;

import com.intellij.openapi.actionSystem.AnAction;
import com.intellij.openapi.actionSystem.AnActionEvent;
import com.intellij.openapi.actionSystem.CommonDataKeys;
import com.intellij.openapi.command.WriteCommandAction;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.editor.Editor;
import com.intellij.openapi.project.Project;
import com.intellij.psi.PsiFile;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

/**
 * Ctrl+/ for Moxie: {@code "// "} goes in after the indentation, and comes out again when every
 * selected line has it.
 *
 * <p>The prefix goes at the START of the line, before the indentation, never after it. A comment
 * placed after the indentation leaves the code indented under a line that looks like prose, and
 * the formatter - which treats {@code "// "} followed by a space or a tab as a line laid out on
 * purpose - then reflows the block as a paragraph the moment it runs. At the start of the line the
 * tab that follows the prefix keeps every commented line in the pre-formatted case, which is what
 * makes commenting a block and formatting it a round trip.
 *
 * <p>Every other language gets the platform action untouched.
 */
public final class MoxieCommentAction extends AnAction {

    private final AnAction original;

    public MoxieCommentAction(@Nullable AnAction original) {
        this.original = original;
    }

    @Override
    public void actionPerformed(@NotNull AnActionEvent event) {
        Editor editor = event.getData(CommonDataKeys.EDITOR);
        PsiFile file = event.getData(CommonDataKeys.PSI_FILE);
        Project project = event.getProject();
        if (editor != null && file != null && project != null
                && file.getLanguage() == MoxieLanguage.INSTANCE) {
            toggle(project, editor.getDocument(), editor);
            return;
        }
        if (original != null) {
            original.actionPerformed(event);
        }
    }

    @Override
    public void update(@NotNull AnActionEvent event) {
        Editor editor = event.getData(CommonDataKeys.EDITOR);
        PsiFile file = event.getData(CommonDataKeys.PSI_FILE);
        if (editor != null && file != null && file.getLanguage() == MoxieLanguage.INSTANCE) {
            event.getPresentation().setEnabledAndVisible(editor.getDocument().isWritable());
            return;
        }
        if (original != null) {
            original.update(event);
        }
    }

    private static void toggle(@NotNull Project project, @NotNull Document doc, @NotNull Editor editor) {
        int selStart = editor.getSelectionModel().getSelectionStart();
        int selEnd = editor.getSelectionModel().getSelectionEnd();
        int first = doc.getLineNumber(Math.max(selStart, 0));
        int last = doc.getLineNumber(Math.max(selEnd, 0));
        // A selection ending at column 0 does not include that line.
        if (last > first && doc.getLineStartOffset(last) == selEnd) {
            last--;
        }
        boolean allCommented = true;
        boolean anyCommented = false;
        for (int line = first; line <= last; line++) {
            if (isBlank(doc, line)) {
                continue;
            }
            if (startsWithComment(doc, doc.getLineStartOffset(line))) {
                anyCommented = true;
            } else {
                allCommented = false;
            }
        }
        final boolean remove = allCommented && anyCommented;
        final int from = first;
        final int to = last;
        WriteCommandAction.runWriteCommandAction(project, remove ? "Uncomment" : "Comment", null, () -> {
            for (int line = from; line <= to; line++) {
                if (isBlank(doc, line)) {
                    continue;
                }
                int start = doc.getLineStartOffset(line);
                if (remove) {
                    if (!startsWithComment(doc, start)) {
                        continue;
                    }
                    // Take the space too when there is one: "// " is what goes in, so "// " is
                    // what comes out.
                    int strip = 2;
                    if (start + 2 < doc.getTextLength()
                            && doc.getCharsSequence().charAt(start + 2) == ' ') {
                        strip = 3;
                    }
                    doc.deleteString(start, start + strip);
                } else {
                    doc.insertString(start, "// ");
                }
            }
        });
    }

    /** True when the line holds nothing but spaces and tabs. */
    private static boolean isBlank(@NotNull Document doc, int line) {
        int start = doc.getLineStartOffset(line);
        int end = doc.getLineEndOffset(line);
        CharSequence text = doc.getCharsSequence();
        for (int i = start; i < end; i++) {
            char c = text.charAt(i);
            if (c != ' ' && c != '\t') {
                return false;
            }
        }
        return true;
    }

    private static boolean startsWithComment(@NotNull Document doc, int at) {
        CharSequence text = doc.getCharsSequence();
        return at + 1 < doc.getTextLength()
                && text.charAt(at) == '/'
                && text.charAt(at + 1) == '/';
    }
}
