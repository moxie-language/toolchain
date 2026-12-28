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
 * <p>The platform's own toggle could not be made to uncomment in this language, and its decision
 * is internal, so the action is taken over and the rule made explicit: one prefix, added after the
 * indentation and removed with the space that follows it. Both spellings are understood when
 * removing - {@code "// "} and a bare {@code "//"} - because a file may hold comments written
 * either way, and an editor that can only strip what it wrote is not an editor.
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
            int at = firstNonBlank(doc, line);
            if (at < 0) {
                continue;
            }
            if (startsWithComment(doc, at)) {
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
                int at = firstNonBlank(doc, line);
                if (at < 0) {
                    continue;
                }
                if (remove) {
                    if (!startsWithComment(doc, at)) {
                        continue;
                    }
                    // Take the space too when there is one: "// " is what goes in, so "// " is
                    // what comes out.
                    int strip = 2;
                    if (at + 2 < doc.getTextLength() && doc.getCharsSequence().charAt(at + 2) == ' ') {
                        strip = 3;
                    }
                    doc.deleteString(at, at + strip);
                } else {
                    doc.insertString(at, "// ");
                }
            }
        });
    }

    /** The offset of the first character on the line that is not a space or tab, or -1. */
    private static int firstNonBlank(@NotNull Document doc, int line) {
        int start = doc.getLineStartOffset(line);
        int end = doc.getLineEndOffset(line);
        CharSequence text = doc.getCharsSequence();
        for (int i = start; i < end; i++) {
            char c = text.charAt(i);
            if (c != ' ' && c != '\t') {
                return i;
            }
        }
        return -1;
    }

    private static boolean startsWithComment(@NotNull Document doc, int at) {
        CharSequence text = doc.getCharsSequence();
        return at + 1 < doc.getTextLength()
                && text.charAt(at) == '/'
                && text.charAt(at + 1) == '/';
    }
}
