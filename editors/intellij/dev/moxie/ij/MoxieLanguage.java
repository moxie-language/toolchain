package dev.moxie.ij;

import com.intellij.lang.Language;

/** The Moxie language. */
public final class MoxieLanguage extends Language {
    public static final MoxieLanguage INSTANCE = new MoxieLanguage();

    private MoxieLanguage() {
        super("Moxie");
    }
}
