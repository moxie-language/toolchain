package dev.moxie.ij.lexer;

import com.intellij.lexer.LexerBase;
import com.intellij.psi.tree.IElementType;
import org.jetbrains.annotations.NotNull;

/**
 * The Moxie scanner, hand-written against pkg/syntax/scanner.mx.
 *
 * <p>What this has to get right, and why:
 * <ul>
 *   <li>{@code //:directive} is not an ordinary comment: it is a compiler
 *       directive, and the IDE colours it differently. {@code //:build wasm},
 *       {@code //:linkname X}, {@code //:embed f}, {@code //:wasmimport},
 *       {@code //:native-only}, {@code //:norace}, {@code //:nosplit}.</li>
 *   <li>A string is a byte slice and is mutable, but the token is still just a
 *       string literal. Backquoted raw strings are accepted.</li>
 *   <li>{@code []T{:n}} and {@code chan T{:N}} put a colon inside the brackets;
 *       the lexer does not care, but the parser and the highlighter do.</li>
 *   <li>{@code |} is both bitwise or and the concatenation operator - one
 *       token, the parser decides.</li>
 * </ul>
 */
public final class MoxieLexer extends LexerBase {
    private CharSequence buffer;
    private int start;
    private int end;
    private int pos;
    private IElementType token;

    @Override
    public void start(@NotNull CharSequence buffer, int startOffset, int endOffset, int initialState) {
        this.buffer = buffer;
        this.start = startOffset;
        this.end = endOffset;
        this.pos = startOffset;
        this.token = null;
        advance();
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
    public int getBufferEnd() {
        return end;
    }

    @Override
    public @NotNull CharSequence getBufferSequence() {
        return buffer;
    }

    @Override
    public void advance() {
        start = pos;
        if (pos >= end) {
            token = null;
            return;
        }
        char c = buffer.charAt(pos);

        if (c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f') {
            int i = pos;
            while (i < end && isSpace(buffer.charAt(i))) i++;
            pos = i;
            token = com.intellij.psi.TokenType.WHITE_SPACE;
            return;
        }

        if (c == '/' && pos + 1 < end && buffer.charAt(pos + 1) == '/') {
            int i = pos + 2;
            boolean directive = i < end && buffer.charAt(i) == ':';
            while (i < end && buffer.charAt(i) != '\n') i++;
            pos = i;
            token = directive ? MoxieTokens.DIRECTIVE : MoxieTokens.LINE_COMMENT;
            return;
        }

        if (c == '/' && pos + 1 < end && buffer.charAt(pos + 1) == '*') {
            int i = pos + 2;
            while (i + 1 < end && !(buffer.charAt(i) == '*' && buffer.charAt(i + 1) == '/')) i++;
            pos = Math.min(end, i + 2);
            token = MoxieTokens.BLOCK_COMMENT;
            return;
        }

        if (isIdentStart(c)) {
            int i = pos + 1;
            while (i < end && isIdentPart(buffer.charAt(i))) i++;
            String word = buffer.subSequence(pos, i).toString();
            pos = i;
            MoxieTokenType kw = MoxieTokens.KEYWORDS.get(word);
            if (kw != null) {
                token = kw;
            } else {
                // A predeclared name: a builtin type, nil/true/false, or one of
                // the slice builtins (push/pop/put/resize) that replace append.
                MoxieTokenType bi = MoxieTokens.BUILTINS.get(word);
                token = bi != null ? bi : MoxieTokens.IDENTIFIER;
            }
            return;
        }

        if (c >= '0' && c <= '9') {
            token = scanNumber();
            return;
        }

        if (c == '"') {
            token = scanQuoted('"', MoxieTokens.STRING_LITERAL);
            return;
        }
        if (c == '`') {
            token = scanRaw();
            return;
        }
        if (c == '\'') {
            token = scanQuoted('\'', MoxieTokens.RUNE_LITERAL);
            return;
        }

        token = scanOperator();
    }

    private IElementType scanNumber() {
        int i = pos;
        boolean isFloat = false;
        if (buffer.charAt(i) == '0' && i + 1 < end) {
            char n = buffer.charAt(i + 1);
            if (n == 'x' || n == 'X' || n == 'b' || n == 'B' || n == 'o' || n == 'O') {
                i += 2;
                while (i < end && (isHex(buffer.charAt(i)) || buffer.charAt(i) == '_')) i++;
                pos = i;
                return MoxieTokens.INT_LITERAL;
            }
        }
        while (i < end && (Character.isDigit(buffer.charAt(i)) || buffer.charAt(i) == '_')) i++;
        if (i < end && buffer.charAt(i) == '.') {
            // A dot followed by a digit is a fraction; a bare dot is a selector
            // or an ellipsis.
            if (i + 1 < end && Character.isDigit(buffer.charAt(i + 1))) {
                isFloat = true;
                i++;
                while (i < end && (Character.isDigit(buffer.charAt(i)) || buffer.charAt(i) == '_')) i++;
            }
        }
        if (i < end && (buffer.charAt(i) == 'e' || buffer.charAt(i) == 'E')) {
            isFloat = true;
            i++;
            if (i < end && (buffer.charAt(i) == '+' || buffer.charAt(i) == '-')) i++;
            while (i < end && Character.isDigit(buffer.charAt(i))) i++;
        }
        if (i < end && buffer.charAt(i) == 'i') {
            pos = i + 1;
            return MoxieTokens.IMAG_LITERAL;
        }
        pos = i;
        return isFloat ? MoxieTokens.FLOAT_LITERAL : MoxieTokens.INT_LITERAL;
    }

    private IElementType scanQuoted(char quote, MoxieTokenType kind) {
        int i = pos + 1;
        while (i < end) {
            char c = buffer.charAt(i);
            if (c == '\\') {
                i += 2;
                continue;
            }
            if (c == quote) {
                pos = i + 1;
                return kind;
            }
            if (c == '\n' && quote != '`') {
                // Unterminated: stop at the newline so the rest of the file is
                // still lexed.
                pos = i;
                return kind;
            }
            i++;
        }
        pos = end;
        return kind;
    }

    private IElementType scanRaw() {
        int i = pos + 1;
        while (i < end && buffer.charAt(i) != '`') i++;
        pos = Math.min(end, i + 1);
        return MoxieTokens.STRING_LITERAL;
    }

    private IElementType scanOperator() {
        char c = buffer.charAt(pos);
        char c1 = pos + 1 < end ? buffer.charAt(pos + 1) : 0;
        char c2 = pos + 2 < end ? buffer.charAt(pos + 2) : 0;

        switch (c) {
            case ':':
                if (c1 == '=') { pos += 2; return MoxieTokens.DEFINE; }
                pos++;
                return MoxieTokens.COLON;
            case '=':
                if (c1 == '=') { pos += 2; return MoxieTokens.EQL; }
                pos++;
                return MoxieTokens.ASSIGN;
            case '!':
                if (c1 == '=') { pos += 2; return MoxieTokens.NEQ; }
                pos++;
                return MoxieTokens.NOT;
            case '<':
                if (c1 == '-') { pos += 2; return MoxieTokens.ARROW; }
                if (c1 == '<' && c2 == '=') { pos += 3; return MoxieTokens.SHL_ASSIGN; }
                if (c1 == '<') { pos += 2; return MoxieTokens.SHL; }
                if (c1 == '=') { pos += 2; return MoxieTokens.LEQ; }
                pos++;
                return MoxieTokens.LSS;
            case '>':
                if (c1 == '>' && c2 == '=') { pos += 3; return MoxieTokens.SHR_ASSIGN; }
                if (c1 == '>') { pos += 2; return MoxieTokens.SHR; }
                if (c1 == '=') { pos += 2; return MoxieTokens.GEQ; }
                pos++;
                return MoxieTokens.GTR;
            case '+':
                if (c1 == '+') { pos += 2; return MoxieTokens.INC; }
                if (c1 == '=') { pos += 2; return MoxieTokens.PLUS_ASSIGN; }
                pos++;
                return MoxieTokens.ADD;
            case '-':
                if (c1 == '-') { pos += 2; return MoxieTokens.DEC; }
                if (c1 == '=') { pos += 2; return MoxieTokens.MINUS_ASSIGN; }
                pos++;
                return MoxieTokens.SUB;
            case '*':
                if (c1 == '=') { pos += 2; return MoxieTokens.MUL_ASSIGN; }
                pos++;
                return MoxieTokens.MUL;
            case '/':
                if (c1 == '=') { pos += 2; return MoxieTokens.DIV_ASSIGN; }
                pos++;
                return MoxieTokens.DIV;
            case '%':
                if (c1 == '=') { pos += 2; return MoxieTokens.REM_ASSIGN; }
                pos++;
                return MoxieTokens.REM;
            case '&':
                if (c1 == '&') { pos += 2; return MoxieTokens.AND_AND; }
                if (c1 == '^' && c2 == '=') { pos += 3; return MoxieTokens.AND_NOT_ASSIGN; }
                if (c1 == '^') { pos += 2; return MoxieTokens.AND_NOT; }
                if (c1 == '=') { pos += 2; return MoxieTokens.AND_ASSIGN; }
                pos++;
                return MoxieTokens.AND;
            case '|':
                if (c1 == '|') { pos += 2; return MoxieTokens.OR_OR; }
                if (c1 == '=') { pos += 2; return MoxieTokens.OR_ASSIGN; }
                pos++;
                return MoxieTokens.OR;
            case '^':
                if (c1 == '=') { pos += 2; return MoxieTokens.XOR_ASSIGN; }
                pos++;
                return MoxieTokens.XOR;
            case '~':
                pos++;
                return MoxieTokens.TILDE;
            case '(':
                pos++;
                return MoxieTokens.LPAREN;
            case ')':
                pos++;
                return MoxieTokens.RPAREN;
            case '[':
                pos++;
                return MoxieTokens.LBRACK;
            case ']':
                pos++;
                return MoxieTokens.RBRACK;
            case '{':
                pos++;
                return MoxieTokens.LBRACE;
            case '}':
                pos++;
                return MoxieTokens.RBRACE;
            case ',':
                pos++;
                return MoxieTokens.COMMA;
            case ';':
                pos++;
                return MoxieTokens.SEMI;
            case '.':
                if (c1 == '.' && c2 == '.') { pos += 3; return MoxieTokens.ELLIPSIS; }
                pos++;
                return MoxieTokens.DOT;
            default:
                pos++;
                return MoxieTokens.BAD_CHARACTER;
        }
    }

    private static boolean isSpace(char c) {
        return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f';
    }

    private static boolean isHex(char c) {
        return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F');
    }

    private static boolean isIdentStart(char c) {
        return c == '_' || Character.isLetter(c);
    }

    private static boolean isIdentPart(char c) {
        return c == '_' || Character.isLetterOrDigit(c);
    }
}
