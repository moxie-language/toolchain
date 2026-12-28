package dev.moxie.ij;

import com.intellij.extapi.psi.ASTWrapperPsiElement;
import com.intellij.lang.ASTNode;
import com.intellij.lang.ParserDefinition;
import com.intellij.lang.PsiParser;
import com.intellij.lexer.Lexer;
import com.intellij.openapi.project.Project;
import com.intellij.psi.FileViewProvider;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.tree.IElementType;
import com.intellij.psi.tree.IFileElementType;
import com.intellij.psi.tree.TokenSet;
import dev.moxie.ij.lexer.MoxieLexer;
import dev.moxie.ij.lexer.MoxiePsiLexer;
import dev.moxie.ij.lexer.MoxieTokens;
import dev.moxie.ij.parser.MoxieParser;
import org.jetbrains.annotations.NotNull;

/** Wires the lexer, the parser and the file node into the platform. */
public final class MoxieParserDefinition implements ParserDefinition {
    public static final IFileElementType FILE =
            new IFileElementType(MoxieLanguage.INSTANCE);

    @Override
    public @NotNull Lexer createLexer(Project project) {
        // Comments are invisible to the parser; the highlighter has its own
        // MoxieLexer, so their colouring is unaffected.
        return new MoxiePsiLexer();
    }

    @Override
    public @NotNull PsiParser createParser(Project project) {
        return new MoxieParser();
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
        return MoxieTokens.COMMENTS;
    }

    @Override
    public @NotNull TokenSet getStringLiteralElements() {
        return MoxieTokens.STRINGS;
    }

    @Override
    public @NotNull PsiElement createElement(ASTNode node) {
        // An identifier is a NAME, which is what the platform renames; every other node stays
        // generic. This is the whole of the typed PSI: rename needs a named element as its
        // target, and the reference contributor supplies the uses.
        if (node.getFirstChildNode() == null
                && node.getElementType() == dev.moxie.ij.lexer.MoxieTokens.IDENTIFIER) {
            return new dev.moxie.ij.psi.MoxieIdent(node);
        }
        return new ASTWrapperPsiElement(node);
    }

    @Override
    public @NotNull PsiFile createFile(@NotNull FileViewProvider viewProvider) {
        return new MoxieFile(viewProvider);
    }

    /** A Moxie source file. */
    public static final class MoxieFile extends com.intellij.extapi.psi.PsiFileBase {
        public MoxieFile(@NotNull FileViewProvider viewProvider) {
            super(viewProvider, MoxieLanguage.INSTANCE);
        }

        @Override
        public @NotNull MoxieFileType getFileType() {
            return MoxieFileType.INSTANCE;
        }
    }
}
