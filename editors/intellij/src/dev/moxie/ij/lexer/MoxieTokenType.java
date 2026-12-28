package dev.moxie.ij.lexer;

import com.intellij.lang.Language;
import com.intellij.psi.tree.IElementType;
import dev.moxie.ij.MoxieLanguage;
import org.jetbrains.annotations.NotNull;

/**
 * One lexical token kind. {@code highlight} names the colouring category so the
 * syntax highlighter does not have to keep a parallel map.
 */
public final class MoxieTokenType extends IElementType {
    public enum Highlight {
        KEYWORD, IDENTIFIER, BUILTIN, FUNCTION, NUMBER, STRING, RUNE, COMMENT, DIRECTIVE, OPERATOR, PUNCTUATION, BAD
    }

    private final Highlight highlight;

    public MoxieTokenType(@NotNull String debugName, @NotNull Highlight highlight) {
        super(debugName, (Language) MoxieLanguage.INSTANCE);
        this.highlight = highlight;
    }

    public Highlight highlight() {
        return highlight;
    }
}
