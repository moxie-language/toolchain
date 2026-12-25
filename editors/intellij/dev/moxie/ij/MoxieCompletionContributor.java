package dev.moxie.ij;

import com.intellij.codeInsight.completion.CompletionContributor;
import com.intellij.codeInsight.completion.CompletionParameters;
import com.intellij.codeInsight.completion.CompletionProvider;
import com.intellij.codeInsight.completion.CompletionResultSet;
import com.intellij.codeInsight.completion.CompletionType;
import com.intellij.codeInsight.lookup.LookupElementBuilder;
import com.intellij.lang.ASTNode;
import com.intellij.psi.PsiElement;
import com.intellij.psi.PsiFile;
import com.intellij.psi.util.PsiTreeUtil;
import com.intellij.util.ProcessingContext;
import dev.moxie.ij.lexer.MoxieTokens;
import dev.moxie.ij.psi.MoxieElementTypes;
import org.jetbrains.annotations.NotNull;

import java.util.HashSet;
import java.util.Set;

/**
 * Keywords, predeclared names, and every declaration name in the file. Moxie has
 * no cross-package symbol index in the IDE yet, so in-file is the honest scope.
 */
public final class MoxieCompletionContributor extends CompletionContributor {
    public MoxieCompletionContributor() {
        extend(CompletionType.BASIC, com.intellij.patterns.PlatformPatterns.psiElement(),
                new CompletionProvider<>() {
                    @Override
                    protected void addCompletions(@NotNull CompletionParameters parameters,
                                                  @NotNull ProcessingContext context,
                                                  @NotNull CompletionResultSet result) {
                        for (String kw : MoxieTokens.KEYWORDS.keySet()) {
                            result.addElement(LookupElementBuilder.create(kw).withTypeText("keyword", true));
                        }
                        for (String bi : MoxieTokens.BUILTINS.keySet()) {
                            result.addElement(LookupElementBuilder.create(bi).withTypeText("builtin", true));
                        }
                        PsiFile file = parameters.getOriginalFile();
                        Set<String> seen = new HashSet<>();
                        for (PsiElement e : PsiTreeUtil.collectElementsOfType(file, PsiElement.class)) {
                            ASTNode n = e.getNode();
                            if (n == null || n.getElementType() != MoxieElementTypes.NAME_DECL) continue;
                            String text = n.getText();
                            if (text == null || text.isEmpty() || !seen.add(text)) continue;
                            result.addElement(LookupElementBuilder.create(text).withTypeText("declared here", true));
                        }
                    }
                });
    }
}
