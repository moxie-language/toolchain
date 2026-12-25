package dev.moxie.ij.highlight;

import com.intellij.lang.ASTNode;
import com.intellij.lang.folding.FoldingBuilderEx;
import com.intellij.lang.folding.FoldingDescriptor;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.project.DumbAware;
import com.intellij.openapi.util.TextRange;
import com.intellij.psi.PsiElement;
import com.intellij.psi.tree.IElementType;
import dev.moxie.ij.psi.MoxieElementTypes;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import java.util.ArrayList;
import java.util.List;

/**
 * Folds bodies and declaration groups. A Moxie file is long function bodies and
 * long import blocks, so those two are what is worth folding.
 */
public final class MoxieFoldingBuilder extends FoldingBuilderEx implements DumbAware {
    private static boolean foldable(IElementType t) {
        return t == MoxieElementTypes.BLOCK
                || t == MoxieElementTypes.FIELD_LIST
                || t == MoxieElementTypes.IMPORT_DECL
                || t == MoxieElementTypes.ENUM_DECL
                || t == MoxieElementTypes.VAR_DECL
                || t == MoxieElementTypes.CONST_DECL
                || t == MoxieElementTypes.TYPE_DECL;
    }

    @Override
    public FoldingDescriptor @NotNull [] buildFoldRegions(@NotNull PsiElement root,
                                                          @NotNull Document document,
                                                          boolean quick) {
        List<FoldingDescriptor> out = new ArrayList<>();
        collect(root.getNode(), out);
        return out.toArray(new FoldingDescriptor[0]);
    }

    private void collect(ASTNode node, List<FoldingDescriptor> out) {
        if (node == null) return;
        if (foldable(node.getElementType())) {
            TextRange range = node.getTextRange();
            if (range.getLength() > 1) {
                out.add(new FoldingDescriptor(node, range));
            }
            return;
        }
        for (ASTNode child = node.getFirstChildNode(); child != null; child = child.getTreeNext()) {
            collect(child, out);
        }
    }

    @Override
    public @Nullable String getPlaceholderText(@NotNull ASTNode node) {
        if (node.getElementType() == MoxieElementTypes.BLOCK) return "{...}";
        return "...";
    }

    @Override
    public boolean isCollapsedByDefault(@NotNull ASTNode node) {
        return false;
    }
}
