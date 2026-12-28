package dev.moxie.ij;

import com.intellij.openapi.actionSystem.ActionManager;
import com.intellij.openapi.actionSystem.AnAction;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.startup.StartupActivity;
import org.jetbrains.annotations.NotNull;

/**
 * Puts {@link MoxieCommentAction} in place of the platform's line-comment action.
 *
 * <p>The replacement is by action id, so the Ctrl+/ binding the keymap already holds resolves to
 * ours without shipping a keymap. The original action is kept and called for every other
 * language, so this changes one behaviour in one language and nothing else.
 */
public final class MoxieCommentInstaller implements StartupActivity.DumbAware {

    private static final String ACTION_ID = "CommentByLineComment";

    private static volatile boolean installed;

    @Override
    public void runActivity(@NotNull Project project) {
        if (installed) {
            return;
        }
        installed = true;
        ActionManager manager = ActionManager.getInstance();
        AnAction original = manager.getAction(ACTION_ID);
        if (original instanceof MoxieCommentAction) {
            return;
        }
        manager.replaceAction(ACTION_ID, new MoxieCommentAction(original));
    }
}
