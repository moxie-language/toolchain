package dev.moxie.ij.manifest;

import com.intellij.extapi.psi.PsiFileBase;
import com.intellij.openapi.fileTypes.FileType;
import com.intellij.psi.FileViewProvider;
import org.jetbrains.annotations.NotNull;

/** A MANIFEST as a PSI file: one node holding its lines. */
public final class ManifestPsiFile extends PsiFileBase {
    public ManifestPsiFile(@NotNull FileViewProvider viewProvider) {
        super(viewProvider, ManifestLanguage.INSTANCE);
    }

    @Override
    public @NotNull FileType getFileType() {
        return ManifestFileType.INSTANCE;
    }

    @Override
    public String toString() {
        return "MANIFEST";
    }
}
