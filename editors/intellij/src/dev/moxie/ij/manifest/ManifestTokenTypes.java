package dev.moxie.ij.manifest;

import com.intellij.psi.tree.IElementType;
import dev.moxie.ij.psi.MoxieElementType;

/** Token kinds of a MANIFEST: four line shapes and their punctuation. */
public final class ManifestTokenTypes {
    private ManifestTokenTypes() {}

    public static final IElementType KEYWORD = new MoxieElementType("MANIFEST_KEYWORD");
    public static final IElementType PATH = new MoxieElementType("MANIFEST_PATH");
    public static final IElementType WORD = new MoxieElementType("MANIFEST_WORD");
    public static final IElementType COMMENT = new MoxieElementType("MANIFEST_COMMENT");
    public static final IElementType PUNCT = new MoxieElementType("MANIFEST_PUNCT");
}
