package dev.moxie.ij.manifest;

import com.intellij.lexer.Lexer;
import com.intellij.openapi.editor.DefaultLanguageHighlighterColors;
import com.intellij.openapi.editor.colors.TextAttributesKey;
import com.intellij.openapi.fileTypes.SyntaxHighlighterBase;
import com.intellij.psi.tree.IElementType;
import org.jetbrains.annotations.NotNull;

import java.util.HashMap;
import java.util.Map;

import static com.intellij.openapi.editor.colors.TextAttributesKey.createTextAttributesKey;

/** Keywords, repository paths and refs of a MANIFEST. */
public final class ManifestSyntaxHighlighter extends SyntaxHighlighterBase {
    public static final TextAttributesKey KEYWORD =
            createTextAttributesKey("MANIFEST_KEYWORD", DefaultLanguageHighlighterColors.KEYWORD);
    public static final TextAttributesKey PATH =
            createTextAttributesKey("MANIFEST_REPO_PATH", DefaultLanguageHighlighterColors.CLASS_NAME);
    public static final TextAttributesKey WORD =
            createTextAttributesKey("MANIFEST_REF", DefaultLanguageHighlighterColors.IDENTIFIER);
    public static final TextAttributesKey COMMENT =
            createTextAttributesKey("MANIFEST_COMMENT", DefaultLanguageHighlighterColors.LINE_COMMENT);
    public static final TextAttributesKey PUNCT =
            createTextAttributesKey("MANIFEST_PUNCT", DefaultLanguageHighlighterColors.BRACES);

    private static final Map<IElementType, TextAttributesKey[]> KEYS = new HashMap<>();

    static {
        KEYS.put(ManifestTokenTypes.KEYWORD, new TextAttributesKey[]{KEYWORD});
        KEYS.put(ManifestTokenTypes.PATH, new TextAttributesKey[]{PATH});
        KEYS.put(ManifestTokenTypes.WORD, new TextAttributesKey[]{WORD});
        KEYS.put(ManifestTokenTypes.COMMENT, new TextAttributesKey[]{COMMENT});
        KEYS.put(ManifestTokenTypes.PUNCT, new TextAttributesKey[]{PUNCT});
    }

    @Override
    public @NotNull Lexer getHighlightingLexer() {
        return new ManifestLexer();
    }

    @Override
    public TextAttributesKey @NotNull [] getTokenHighlights(IElementType tokenType) {
        TextAttributesKey[] keys = KEYS.get(tokenType);
        return keys == null ? new TextAttributesKey[0] : keys;
    }
}
