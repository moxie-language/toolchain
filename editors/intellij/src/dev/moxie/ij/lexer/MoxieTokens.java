package dev.moxie.ij.lexer;

import com.intellij.psi.tree.IElementType;
import com.intellij.psi.tree.TokenSet;
import dev.moxie.ij.lexer.MoxieTokenType.Highlight;

import java.util.LinkedHashMap;
import java.util.Map;

/**
 * Every token kind Moxie has, matching pkg/token/tokens.mx.
 *
 * <p>Keywords are the set the scanner in pkg/syntax/scanner.mx recognises:
 * there is no {@code go} and no {@code fallthrough}; {@code enum} is Moxie's
 * positional constant block. {@code make}, {@code new}, {@code append},
 * {@code complex}, {@code real} and {@code imag} are NOT keywords - they are
 * undefined identifiers, so they are highlighted as builtins-gone.
 */
public final class MoxieTokens {
    private MoxieTokens() {}

    // keyword -> token
    public static final Map<String, MoxieTokenType> KEYWORDS = new LinkedHashMap<>();

    private static MoxieTokenType kw(String name) {
        MoxieTokenType t = new MoxieTokenType(name, Highlight.KEYWORD);
        KEYWORDS.put(name, t);
        return t;
    }

    /** Identifiers that the language predeclares but that are not keywords. */
    public static final Map<String, MoxieTokenType> BUILTINS = new LinkedHashMap<>();

    private static MoxieTokenType bi(String name) {
        MoxieTokenType t = new MoxieTokenType(name, Highlight.BUILTIN);
        BUILTINS.put(name, t);
        return t;
    }

    /**
     * A predeclared name that is called, not a type: `push`, `pop`, `copy`. They
     * take the function colour because they are functions, and painting them as
     * types said the opposite of what the language does with them.
     */
    private static MoxieTokenType bf(String name) {
        MoxieTokenType t = new MoxieTokenType(name, Highlight.FUNCTION);
        BUILTINS.put(name, t);
        return t;
    }

    // Declarations.
    public static final MoxieTokenType PACKAGE = kw("package");
    public static final MoxieTokenType IMPORT = kw("import");
    public static final MoxieTokenType FUNC = kw("func");
    public static final MoxieTokenType VAR = kw("var");
    public static final MoxieTokenType CONST = kw("const");
    public static final MoxieTokenType ENUM = kw("enum");
    public static final MoxieTokenType TYPE = kw("type");
    public static final MoxieTokenType STRUCT = kw("struct");
    public static final MoxieTokenType INTERFACE = kw("interface");
    public static final MoxieTokenType MAP = kw("map");
    public static final MoxieTokenType CHAN = kw("chan");

    // Statements.
    public static final MoxieTokenType IF = kw("if");
    public static final MoxieTokenType ELSE = kw("else");
    public static final MoxieTokenType FOR = kw("for");
    public static final MoxieTokenType RANGE = kw("range");
    public static final MoxieTokenType SWITCH = kw("switch");
    public static final MoxieTokenType SELECT = kw("select");
    public static final MoxieTokenType CASE = kw("case");
    public static final MoxieTokenType DEFAULT = kw("default");
    public static final MoxieTokenType RETURN = kw("return");
    public static final MoxieTokenType BREAK = kw("break");
    public static final MoxieTokenType CONTINUE = kw("continue");
    public static final MoxieTokenType GOTO = kw("goto");
    public static final MoxieTokenType DEFER = kw("defer");
    public static final MoxieTokenType IOTA = kw("iota");

    // Literals and names.
    public static final MoxieTokenType IDENTIFIER = new MoxieTokenType("identifier", Highlight.IDENTIFIER);
    public static final MoxieTokenType INT_LITERAL = new MoxieTokenType("integer", Highlight.NUMBER);
    public static final MoxieTokenType FLOAT_LITERAL = new MoxieTokenType("float", Highlight.NUMBER);
    public static final MoxieTokenType IMAG_LITERAL = new MoxieTokenType("imaginary", Highlight.NUMBER);
    public static final MoxieTokenType RUNE_LITERAL = new MoxieTokenType("rune", Highlight.RUNE);
    public static final MoxieTokenType STRING_LITERAL = new MoxieTokenType("string", Highlight.STRING);

    public static final MoxieTokenType LINE_COMMENT = new MoxieTokenType("line comment", Highlight.COMMENT);
    public static final MoxieTokenType BLOCK_COMMENT = new MoxieTokenType("block comment", Highlight.COMMENT);
    /** A compiler directive: {@code //:name args}. */
    public static final MoxieTokenType DIRECTIVE = new MoxieTokenType("directive", Highlight.DIRECTIVE);

    // Operators, named as pkg/token/tokens.mx names them.
    public static final MoxieTokenType ASSIGN = op("=");
    public static final MoxieTokenType DEFINE = op(":=");
    public static final MoxieTokenType ARROW = op("<-");
    public static final MoxieTokenType NOT = op("!");
    public static final MoxieTokenType TILDE = op("~");
    public static final MoxieTokenType OR_OR = op("||");
    public static final MoxieTokenType AND_AND = op("&&");
    public static final MoxieTokenType EQL = op("==");
    public static final MoxieTokenType NEQ = op("!=");
    public static final MoxieTokenType LSS = op("<");
    public static final MoxieTokenType LEQ = op("<=");
    public static final MoxieTokenType GTR = op(">");
    public static final MoxieTokenType GEQ = op(">=");
    public static final MoxieTokenType ADD = op("+");
    public static final MoxieTokenType SUB = op("-");
    public static final MoxieTokenType OR = op("|");
    public static final MoxieTokenType XOR = op("^");
    public static final MoxieTokenType MUL = op("*");
    public static final MoxieTokenType DIV = op("/");
    public static final MoxieTokenType REM = op("%");
    public static final MoxieTokenType AND = op("&");
    public static final MoxieTokenType AND_NOT = op("&^");
    public static final MoxieTokenType SHL = op("<<");
    public static final MoxieTokenType SHR = op(">>");
    public static final MoxieTokenType INC = op("++");
    public static final MoxieTokenType DEC = op("--");
    public static final MoxieTokenType PLUS_ASSIGN = op("+=");
    public static final MoxieTokenType MINUS_ASSIGN = op("-=");
    public static final MoxieTokenType OR_ASSIGN = op("|=");
    public static final MoxieTokenType XOR_ASSIGN = op("^=");
    public static final MoxieTokenType MUL_ASSIGN = op("*=");
    public static final MoxieTokenType DIV_ASSIGN = op("/=");
    public static final MoxieTokenType REM_ASSIGN = op("%=");
    public static final MoxieTokenType AND_ASSIGN = op("&=");
    public static final MoxieTokenType AND_NOT_ASSIGN = op("&^=");
    public static final MoxieTokenType SHL_ASSIGN = op("<<=");
    public static final MoxieTokenType SHR_ASSIGN = op(">>=");

    // Punctuation.
    public static final MoxieTokenType LPAREN = punct("(");
    public static final MoxieTokenType RPAREN = punct(")");
    public static final MoxieTokenType LBRACK = punct("[");
    public static final MoxieTokenType RBRACK = punct("]");
    public static final MoxieTokenType LBRACE = punct("{");
    public static final MoxieTokenType RBRACE = punct("}");
    public static final MoxieTokenType COMMA = punct(",");
    public static final MoxieTokenType SEMI = punct(";");
    public static final MoxieTokenType COLON = punct(":");
    public static final MoxieTokenType DOT = punct(".");
    public static final MoxieTokenType ELLIPSIS = punct("...");

    public static final MoxieTokenType BAD_CHARACTER =
            new MoxieTokenType("bad character", Highlight.BAD);

    private static MoxieTokenType op(String text) {
        return new MoxieTokenType("'" + text + "'", Highlight.OPERATOR);
    }

    private static MoxieTokenType punct(String text) {
        return new MoxieTokenType("'" + text + "'", Highlight.PUNCTUATION);
    }

    /**
     * Predeclared names that are not keywords. type is one of the builtin types
     * list, plus the slice builtins the language has instead of append/make.
     */
    static {
        for (String t : new String[]{
                "bool", "byte", "rune", "string", "uintptr",
                // int and uint are NOT here on purpose. They are undefined in Moxie - not
                // predeclared, so `var x int` is a compile error - and painting them as
                // builtin types told the reader the opposite of what the checker says. A
                // program may still declare its own `int`, and then it is a plain name.
                "int8", "int16", "int32", "int64",
                "uint8", "uint16", "uint32", "uint64",
                "float32", "float64",
        }) {
            bi(t);
        }
        for (String b : new String[]{
                "nil", "true", "false",
                "shutdown", "closed", "make", "new", "append",
                "complex", "real", "imag", "any", "error",
                // The interface every builtin type satisfies; predeclared, not declared
                // by any package the index sees.
                "Stringer",
        }) {
            bi(b);
        }
        // The slice mutators and the other predeclared calls.
        for (String f : new String[]{
                "push", "pop", "put", "resize", "len", "cap", "copy", "delete",
                "close", "panic", "print", "println", "spawn",
        }) {
            bf(f);
        }
    }

    public static final TokenSet COMMENTS = TokenSet.create(LINE_COMMENT, BLOCK_COMMENT, DIRECTIVE);
    public static final TokenSet WHITESPACE = TokenSet.create(
            com.intellij.psi.TokenType.WHITE_SPACE);
    public static final TokenSet STRINGS = TokenSet.create(STRING_LITERAL, RUNE_LITERAL);
    public static final TokenSet BRACES = TokenSet.create(LBRACE, RBRACE);
    public static final TokenSet BRACKETS = TokenSet.create(LBRACK, RBRACK);
    public static final TokenSet PARENS = TokenSet.create(LPAREN, RPAREN);
    public static final TokenSet KEYWORD_SET = TokenSet.create(
            KEYWORDS.values().toArray(new IElementType[0]));
}
