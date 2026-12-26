package dev.moxie.ij.manifest;

import com.intellij.lang.ASTNode;
import com.intellij.lang.ParserDefinition;
import com.intellij.lang.PsiParser;
import com.intellij.lexer.Lexer;
import com.intellij.openapi.project.Project;
import com.intellij.psi.FileViewProvider;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.tree.IFileElementType;
import com.intellij.psi.tree.TokenSet;
import org.jetbrains.annotations.NotNull;

public final class ManifestParserDefinition implements ParserDefinition {
    public static final IFileElementType FILE = new IFileElementType(ManifestLanguage.INSTANCE);

    @Override
    public @NotNull Lexer createLexer(Project project) {
        return new ManifestLexer();
    }

    @Override
    public @NotNull PsiParser createParser(Project project) {
        return new ManifestParser();
    }

    @Override
    public @NotNull IFileElementType getFileNodeType() {
        return FILE;
    }

    @Override
    public @NotNull TokenSet getWhitespaceTokens() {
        return TokenSet.create(com.intellij.psi.TokenType.WHITE_SPACE);
    }

    @Override
    public @NotNull TokenSet getCommentTokens() {
        return TokenSet.create(ManifestTokenTypes.COMMENT);
    }

    @Override
    public @NotNull TokenSet getStringLiteralElements() {
        return TokenSet.EMPTY;
    }

    @Override
    public @NotNull PsiElement createElement(ASTNode node) {
        return new com.intellij.psi.impl.source.tree.LeafPsiElement(node.getElementType(), node.getText());
    }

    @Override
    public @NotNull PsiFile createFile(@NotNull FileViewProvider viewProvider) {
        return new ManifestPsiFile(viewProvider);
    }
}
