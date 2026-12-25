package dev.moxie.ij.run;

import com.intellij.openapi.application.ApplicationManager;
import com.intellij.openapi.components.PersistentStateComponent;
import com.intellij.openapi.components.State;
import com.intellij.openapi.components.Storage;
import org.jetbrains.annotations.NotNull;

import java.io.File;

/**
 * Where the tools live. The transpiler is one binary plus a Moxie source tree
 * (MOXIEROOT) it reads the stdlib from; TinyGo and its Go toolchain are what
 * turn the emitted module into a wasm or native binary.
 */
@State(name = "MoxieSettings", storages = @Storage("moxie.xml"))
public final class MoxieSettings implements PersistentStateComponent<MoxieSettings.Settings> {
    public static final class Settings {
        /** mxtogo binary; empty means "mxtogo on PATH". */
        public String mxtogoPath = "";
        /** The Moxie source tree that MOXIEROOT points at. */
        public String moxieRoot = "";
        /** tinygo binary; empty means "tinygo on PATH". */
        public String tinygoPath = "";
        /** Directory holding the go 1.26 toolchain TinyGo needs; empty means PATH. */
        public String goBinDir = "";
        /** JS shim the wasm page loads; empty means <moxieRoot>/tests/mxtogo/moxie.js. */
        public String wasmShim = "";
        /** moxiefmt binary; empty means "find it", and a missing tool disables reformatting. */
        public String moxiefmtPath = "";
    }

    private Settings state = new Settings();

    public static MoxieSettings getInstance() {
        return ApplicationManager.getApplication().getService(MoxieSettings.class);
    }

    @Override
    public @NotNull Settings getState() {
        return state;
    }

    @Override
    public void loadState(@NotNull Settings state) {
        this.state = state;
    }

    public String mxtogo() {
        return firstExisting(state.mxtogoPath, "mxtogo", "mxtogo-bin");
    }

    public String tinygo() {
        return firstExisting(state.tinygoPath, "tinygo");
    }

    /**
     * An IDE started from a desktop launcher gets a minimal PATH, so a bare
     * program name is not enough: look in the places a user installs a tool
     * before falling back to PATH.
     */
    private static String firstExisting(String configured, String... names) {
        if (!blank(configured)) return configured;
        String home = System.getProperty("user.home");
        String[] dirs = {home + "/.local/bin", "/usr/local/bin", "/usr/bin", "/bin"};
        for (String name : names) {
            for (String dir : dirs) {
                java.io.File f = new java.io.File(dir, name);
                if (f.canExecute()) return f.getPath();
            }
        }
        return names.length > 0 ? names[0] : "";
    }

    public String moxieRoot() {
        if (!blank(state.moxieRoot)) return state.moxieRoot;
        return new File(System.getProperty("user.home"), "moxie/git.smesh.lol/moxie").getPath();
    }

    public String wasmShim() {
        if (!blank(state.wasmShim)) return state.wasmShim;
        return new File(moxieRoot(), "tests/mxtogo/moxie.js").getPath();
    }

    public String moxiefmt() {
        return firstExisting(state.moxiefmtPath, "moxiefmt");
    }

    public String goBinDir() {
        return blank(state.goBinDir) ? "" : state.goBinDir;
    }

    private static boolean blank(String s) {
        return s == null || s.isBlank();
    }
}
