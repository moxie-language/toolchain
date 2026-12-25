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
        // A Lexer is positioned on its FIRST token after start(); advancing here
        // skipped it, so the PSI tree began one token late and its length did not
        // match the document - which the platform reports as "commitDocument()
        // left PSI inconsistent".
        tokenType = map(base.getTokenType());
        start = base.getTokenStart();
        end = base.getTokenEnd();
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
        tokenType = map(base.getTokenType());
        start = base.getTokenStart();
        end = base.getTokenEnd();
    }

    private static IElementType map(IElementType type) {
        if (type != null && MoxieTokens.COMMENTS.contains(type)) {
            return TokenType.WHITE_SPACE;
        }
        return type;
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
