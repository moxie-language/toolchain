package dev.moxie.ij.lexer;

import com.intellij.lexer.LexerBase;
import com.intellij.lexer.Lexer;
import com.intellij.psi.TokenType;
import com.intellij.psi.tree.IElementType;
import org.jetbrains.annotations.NotNull;

/**
 * The lexer the PSI builder sees: comments come out as whitespace, which the
 * builder skips.
 *
 * <p>The highlighter keeps its own MoxieLexer, so comment colouring is
 * unaffected. The parser is a structural skeleton over declarations and
 * statements, and every comment between a receiver and a name, or between two
 * results, was a token it had no rule for - which surfaced as "expected '{'" on
 * constructs that are perfectly valid.
 */
public final class MoxiePsiLexer extends LexerBase {
    private final MoxieLexer base = new MoxieLexer();
    private IElementType tokenType;
    private int start;
    private int end;

    @Override
    public void start(@NotNull CharSequence buffer, int startOffset, int endOffset, int initialState) {
        base.start(buffer, startOffset, endOffset, initialState);
        advance();
    }

    @Override
    public int getState() {
        return base.getState();
    }

    @Override
    public IElementType getTokenType() {
        return tokenType;
    }

    @Override
    public int getTokenStart() {
        return start;
    }

    @Override
    public int getTokenEnd() {
        return end;
    }

    @Override
    public void advance() {
        base.advance();
        tokenType = base.getTokenType();
        start = base.getTokenStart();
        end = base.getTokenEnd();
        if (tokenType != null && MoxieTokens.COMMENTS.contains(tokenType)) {
            tokenType = TokenType.WHITE_SPACE;
        }
    }

    @Override
    public @NotNull CharSequence getBufferSequence() {
        return base.getBufferSequence();
    }

    @Override
    public int getBufferEnd() {
        return base.getBufferEnd();
    }
}
