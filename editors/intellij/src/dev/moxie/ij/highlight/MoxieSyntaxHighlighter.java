package dev.moxie.ij.highlight;

import com.intellij.lexer.Lexer;
import com.intellij.openapi.editor.DefaultLanguageHighlighterColors;
import com.intellij.openapi.editor.colors.TextAttributesKey;
import com.intellij.openapi.fileTypes.SyntaxHighlighterBase;
import com.intellij.psi.tree.IElementType;
import dev.moxie.ij.lexer.MoxieLexer;
import dev.moxie.ij.lexer.MoxieTokenType;
import dev.moxie.ij.lexer.MoxieTokens;
import org.jetbrains.annotations.NotNull;

import java.util.HashMap;
import java.util.Map;

import static com.intellij.openapi.editor.colors.TextAttributesKey.createTextAttributesKey;

/**
 * Colouring by token class, with the categories the language actually
 * distinguishes: directives are not comments, builtins are not keywords, and a
 * literal that is text reads like a string.
 */
public final class MoxieSyntaxHighlighter extends SyntaxHighlighterBase {
    public static final TextAttributesKey KEYWORD =
            createTextAttributesKey("MOXIE_KEYWORD", DefaultLanguageHighlighterColors.KEYWORD);
    // A builtin type takes the string-literal colour, upright - the Go scheme's
    // choice. PREDEFINED_SYMBOL is italic there and meant for something else.
    public static final TextAttributesKey BUILTIN =
            createTextAttributesKey("MOXIE_BUILTIN", DefaultLanguageHighlighterColors.STRING);
    // A function call or reference. The key's fallback is the scheme's predefined
    // symbol, which is the blue GoLand uses for a builtin name - the platform then
    // resolves the chain itself, which an enforced copy cannot do.
    public static final TextAttributesKey FUNCTION =
            createTextAttributesKey("MOXIE_FUNCTION", DefaultLanguageHighlighterColors.PREDEFINED_SYMBOL);
    // Parameters and package-scope bindings: the Go scheme's rust red.
    public static final TextAttributesKey CONSTANT =
            createTextAttributesKey("MOXIE_CONSTANT", DefaultLanguageHighlighterColors.CONSTANT);

    /**
     * A parameter, a named result or a receiver: the signature's own names. It
     * falls back to the platform's parameter attribute rather than to CONSTANT,
     * because CONSTANT is not in every scheme - Material Oceanic leaves it
     * undefined, so the fallback chain ended at TEXT and the names read as plain
     * identifiers.
     */
    public static final TextAttributesKey PARAMETER =
            createTextAttributesKey("MOXIE_PARAMETER", DefaultLanguageHighlighterColors.PARAMETER);
    public static final TextAttributesKey IDENTIFIER =
            createTextAttributesKey("MOXIE_IDENTIFIER", DefaultLanguageHighlighterColors.IDENTIFIER);
    public static final TextAttributesKey NUMBER =
            createTextAttributesKey("MOXIE_NUMBER", DefaultLanguageHighlighterColors.NUMBER);
    public static final TextAttributesKey STRING =
            createTextAttributesKey("MOXIE_STRING", DefaultLanguageHighlighterColors.STRING);
    public static final TextAttributesKey COMMENT =
            createTextAttributesKey("MOXIE_COMMENT", DefaultLanguageHighlighterColors.LINE_COMMENT);
    public static final TextAttributesKey DIRECTIVE =
            createTextAttributesKey("MOXIE_DIRECTIVE", DefaultLanguageHighlighterColors.METADATA);
    public static final TextAttributesKey OPERATOR =
            createTextAttributesKey("MOXIE_OPERATOR", DefaultLanguageHighlighterColors.OPERATION_SIGN);
    public static final TextAttributesKey PUNCTUATION =
            createTextAttributesKey("MOXIE_PUNCTUATION", DefaultLanguageHighlighterColors.BRACES);
    public static final TextAttributesKey BAD =
            createTextAttributesKey("MOXIE_BAD", DefaultLanguageHighlighterColors.INVALID_STRING_ESCAPE);

    private static final Map<MoxieTokenType.Highlight, TextAttributesKey[]> KEYS = new HashMap<>();

    static {
        KEYS.put(MoxieTokenType.Highlight.KEYWORD, new TextAttributesKey[]{KEYWORD});
        KEYS.put(MoxieTokenType.Highlight.BUILTIN, new TextAttributesKey[]{BUILTIN});
        KEYS.put(MoxieTokenType.Highlight.FUNCTION, new TextAttributesKey[]{FUNCTION});
        KEYS.put(MoxieTokenType.Highlight.IDENTIFIER, new TextAttributesKey[]{IDENTIFIER});
        KEYS.put(MoxieTokenType.Highlight.NUMBER, new TextAttributesKey[]{NUMBER});
        KEYS.put(MoxieTokenType.Highlight.STRING, new TextAttributesKey[]{STRING});
        KEYS.put(MoxieTokenType.Highlight.RUNE, new TextAttributesKey[]{STRING});
        KEYS.put(MoxieTokenType.Highlight.COMMENT, new TextAttributesKey[]{COMMENT});
        KEYS.put(MoxieTokenType.Highlight.DIRECTIVE, new TextAttributesKey[]{DIRECTIVE});
        KEYS.put(MoxieTokenType.Highlight.OPERATOR, new TextAttributesKey[]{OPERATOR});
        KEYS.put(MoxieTokenType.Highlight.PUNCTUATION, new TextAttributesKey[]{PUNCTUATION});
        KEYS.put(MoxieTokenType.Highlight.BAD, new TextAttributesKey[]{BAD});
    }

    @Override
    public @NotNull Lexer getHighlightingLexer() {
        return new MoxieLexer();
    }

    @Override
    public TextAttributesKey @NotNull [] getTokenHighlights(IElementType tokenType) {
        if (tokenType instanceof MoxieTokenType) {
            TextAttributesKey[] keys = KEYS.get(((MoxieTokenType) tokenType).highlight());
            if (keys != null) return keys;
        }
        if (tokenType == com.intellij.psi.TokenType.WHITE_SPACE) return new TextAttributesKey[0];
        return new TextAttributesKey[0];
    }

    /** Builtins are predeclared names, so they colour even inside a comment-free context. */
    public static boolean isBuiltin(String word) {
        return MoxieTokens.BUILTINS.containsKey(word) && !MoxieTokens.KEYWORDS.containsKey(word);
    }
}
