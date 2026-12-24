package dev.moxie.ij;

import com.intellij.lang.Commenter;
import org.jetbrains.annotations.Nullable;

/** Moxie has {@code //} and {@code /* *\/} comments; directives are comments too. */
public final class MoxieCommenter implements Commenter {
    @Override
    public @Nullable String getLineCommentPrefix() {
        return "//";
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
