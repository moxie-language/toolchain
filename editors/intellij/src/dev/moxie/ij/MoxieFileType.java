package dev.moxie.ij;

import com.intellij.openapi.fileTypes.LanguageFileType;
import com.intellij.openapi.util.IconLoader;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import javax.swing.Icon;

/** .mx files. */
public final class MoxieFileType extends LanguageFileType {
    public static final MoxieFileType INSTANCE = new MoxieFileType();

    private MoxieFileType() {
        super(MoxieLanguage.INSTANCE);
    }

    @Override
    public @NotNull String getName() {
        return "Moxie";
    }

    @Override
    public @NotNull String getDescription() {
        return "Moxie source file";
    }

    @Override
    public @NotNull String getDefaultExtension() {
        return "mx";
    }

    @Override
    public @Nullable Icon getIcon() {
        return IconLoader.getIcon("/icons/moxie.svg", MoxieFileType.class);
    }
}
