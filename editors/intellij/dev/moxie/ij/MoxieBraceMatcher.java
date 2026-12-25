package dev.moxie.ij;

import com.intellij.lang.BracePair;
import com.intellij.lang.PairedBraceMatcher;
import com.intellij.psi.PsiFile;
import com.intellij.psi.tree.IElementType;
import dev.moxie.ij.lexer.MoxieTokens;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

/** Braces, brackets and parentheses. */
public final class MoxieBraceMatcher implements PairedBraceMatcher {
    private static final BracePair[] PAIRS = {
            new BracePair(MoxieTokens.LBRACE, MoxieTokens.RBRACE, true),
            new BracePair(MoxieTokens.LBRACK, MoxieTokens.RBRACK, false),
            new BracePair(MoxieTokens.LPAREN, MoxieTokens.RPAREN, false),
    };

    @Override
    public BracePair @NotNull [] getPairs() {
        return PAIRS;
    }

    @Override
    public boolean isPairedBracesAllowedBeforeType(@NotNull IElementType lbraceType,
                                                   @Nullable IElementType contextType) {
        return true;
    }

    @Override
    public int getCodeConstructStart(PsiFile file, int openingBraceOffset) {
        return openingBraceOffset;
    }
}
