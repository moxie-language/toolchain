package dev.moxie.ij.psi;

import com.intellij.lang.Language;
import com.intellij.psi.tree.IElementType;
import dev.moxie.ij.MoxieLanguage;
import org.jetbrains.annotations.NotNull;

/** One node kind of the Moxie tree. */
public final class MoxieElementType extends IElementType {
    public MoxieElementType(@NotNull String debugName) {
        super(debugName, (Language) MoxieLanguage.INSTANCE);
    }
}
