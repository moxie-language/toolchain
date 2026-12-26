package dev.moxie.ij.manifest;

import com.intellij.lang.Language;

/** The MANIFEST config format, a language of its own. */
public final class ManifestLanguage extends Language {
    public static final ManifestLanguage INSTANCE = new ManifestLanguage();

    private ManifestLanguage() {
        super("MANIFEST");
    }
}
