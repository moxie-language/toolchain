package dev.moxie.ij.manifest;

import com.intellij.lexer.LexerBase;
import com.intellij.psi.TokenType;
import com.intellij.psi.tree.IElementType;
import org.jetbrains.annotations.NotNull;

/**
 * The MANIFEST format: `repo <path>`, `require <path> <ref>`, a `require (` block,
 * comments with # or //. A word is a keyword, a repository path (it has a slash)
 * or a branch/tag/commit.
 */
public final class ManifestLexer extends LexerBase {
    private CharSequence buffer = "";
    private int start;
    private int end;
    private int pos;
    private IElementType token;

    @Override
    public void start(@NotNull CharSequence buffer, int startOffset, int endOffset, int initialState) {
        this.buffer = buffer;
        this.pos = startOffset;
        this.end = endOffset;
        locate();
    }

    @Override
    public int getState() {
        return 0;
    }

    @Override
    public IElementType getTokenType() {
        return token;
    }

    @Override
    public int getTokenStart() {
        return start;
    }

    @Override
    public int getTokenEnd() {
        return pos;
    }

    @Override
    public void advance() {
        start = pos;
        locate();
    }

    private void locate() {
        start = pos;
        token = null;
        if (pos >= end) {
            return;
        }
        char c = buffer.charAt(pos);
        if (c == ' ' || c == '\t' || c == '\r' || c == '\n') {
            while (pos < end && " \t\r\n".indexOf(buffer.charAt(pos)) >= 0) {
                pos++;
            }
            token = TokenType.WHITE_SPACE;
            return;
        }
        if (c == '#' || (c == '/' && pos + 1 < end && buffer.charAt(pos + 1) == '/')) {
            while (pos < end && buffer.charAt(pos) != '\n') {
                pos++;
            }
            token = ManifestTokenTypes.COMMENT;
            return;
        }
        if (c == '(' || c == ')') {
            pos++;
            token = ManifestTokenTypes.PUNCT;
            return;
        }
        int from = pos;
        while (pos < end && " \t\r\n()#".indexOf(buffer.charAt(pos)) < 0) {
            pos++;
        }
        if (pos == from) {
            pos++;
            token = ManifestTokenTypes.PUNCT;
            return;
        }
        String word = buffer.subSequence(from, pos).toString();
        if (word.equals("repo") || word.equals("require")) {
            token = ManifestTokenTypes.KEYWORD;
        } else if (word.indexOf('/') >= 0) {
            token = ManifestTokenTypes.PATH;
        } else {
            token = ManifestTokenTypes.WORD;
        }
    }

    @Override
    public @NotNull CharSequence getBufferSequence() {
        return buffer;
    }

    @Override
    public int getBufferEnd() {
        return end;
    }
}
