package dev.moxie.ij.manifest;

import com.intellij.lang.ASTNode;
import com.intellij.lang.PsiBuilder;
import com.intellij.lang.PsiParser;
import com.intellij.psi.tree.IElementType;
import org.jetbrains.annotations.NotNull;

/** A MANIFEST is a flat list of lines: the whole file is one node. */
public final class ManifestParser implements PsiParser {
    @Override
    public @NotNull ASTNode parse(@NotNull IElementType root, @NotNull PsiBuilder b) {
        PsiBuilder.Marker m = b.mark();
        while (!b.eof()) {
            b.advanceLexer();
        }
        m.done(root);
        return b.getTreeBuilt();
    }
}
