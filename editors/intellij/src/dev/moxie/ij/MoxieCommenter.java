package dev.moxie.ij;

import com.intellij.lang.Commenter;
import org.jetbrains.annotations.Nullable;

/**
 * Line comments for Moxie.
 *
 * <p>Without this the platform has no prefix: commenting inserted nothing sensible and
 * uncommenting had nothing to strip, which is what "un-comment does not work" looks like from the
 * editor. The action itself is the platform's - it inserts the prefix after the indentation on
 * every selected line, and removes it again when every selected line has it, so the indentation
 * and the line structure survive both directions.
 */
public final class MoxieCommenter implements Commenter {

    @Override
    public @Nullable String getLineCommentPrefix() {
        // A trailing space is part of the prefix: "//x" reads as a broken word, and the action
        // strips the space along with the slashes on the way back.
        return "// ";
    }

    @Override
    public @Nullable String getBlockCommentPrefix() {
        return "/*";
    }

    @Override
    public @Nullable String getBlockCommentSuffix() {
        return "*/";
    }

    @Override
    public @Nullable String getCommentedBlockCommentPrefix() {
        return "/*";
    }

    @Override
    public @Nullable String getCommentedBlockCommentSuffix() {
        return "*/";
    }
}
