package dev.moxie.ij.manifest;

import com.intellij.openapi.fileTypes.LanguageFileType;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import javax.swing.Icon;

/** The file type of a MANIFEST: matched by exact name, not by extension. */
public final class ManifestFileType extends LanguageFileType {
    public static final ManifestFileType INSTANCE = new ManifestFileType();

    private ManifestFileType() {
        super(ManifestLanguage.INSTANCE);
    }

    @Override
    public @NotNull String getName() {
        return "MANIFEST";
    }

    @Override
    public @NotNull String getDescription() {
        return "Moxie repository manifest";
    }

    @Override
    public @NotNull String getDefaultExtension() {
        return "";
    }

    @Override
    public @Nullable Icon getIcon() {
        return null;
    }
}
