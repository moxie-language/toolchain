package dev.moxie.ij.tool;

import com.intellij.execution.configurations.GeneralCommandLine;
import com.intellij.openapi.project.Project;
import dev.moxie.ij.run.MoxieSettings;
import org.jetbrains.annotations.Nullable;

import java.io.File;
import java.nio.file.Files;
import java.util.Arrays;

/**
 * Where the toolchain's command line lives, for the plugin's own calls.
 *
 * <p>Both the checker and the symbol map are `mxtogo` subcommands, so the binary and the root
 * are resolved here once instead of in each caller.
 */
public final class MoxieTool {

    private MoxieTool() {
    }

    /**
     * The compiler that has the subcommands the plugin runs.
     *
     * <p>mxtogo first: it is the transpiling compiler this tree builds with. The legacy build
     * and the installed binary are the fallbacks; a stage4 `moxie` has no `check` or `symbols`
     * and is last for that reason.
     */
    public static @Nullable String binary(Project project) {
        if (project != null) {
            MoxieSettings settings = MoxieSettings.getInstance();
            if (settings != null) {
                String configured = settings.getState().mxtogoPath;
                if (configured != null && !configured.isBlank() && new File(configured).canExecute()) {
                    return configured;
                }
            }
        }
        String mxtogo = onPath("mxtogo");
        if (mxtogo != null) {
            return mxtogo;
        }
        String home = System.getProperty("user.home");
        String[] candidates = {
                home + "/mxc-builds/mxtogo",
                home + "/.local/bin/mxtogo",
                home + "/.local/bin/moxie",
        };
        for (String c : candidates) {
            if (new File(c).canExecute()) {
                return c;
            }
        }
        return onPath("moxie");
    }

    /**
     * The MOXIEROOT to pass, or "" to pass none.
     *
     * <p>Only an explicit setting is honoured. The environment is not a source of truth: an IDE
     * inherits whatever launched it, and a launch environment can name a tree that was current
     * months ago. Such a tree still looks like a source root, so no marker check can tell it
     * from the right one. The toolchain records its own root (`moxie setroot`), so with no
     * setting an empty value is passed, which reads as absent.
     */
    public static String root() {
        MoxieSettings settings = MoxieSettings.getInstance();
        if (settings != null) {
            String root = settings.getState().moxieRoot;
            if (isSourceRoot(root)) {
                return root;
            }
        }
        return "";
    }

    /** A source tree is identified by a file only it has. */
    public static boolean isSourceRoot(@Nullable String path) {
        if (path == null || path.isBlank()) {
            return false;
        }
        return new File(path, "src/runtime/internal/sys/zversion.mx").isFile();
    }

    /** The toolchain variable the checker and the symbol map both need. */
    public static void applyEnvironment(GeneralCommandLine command) {
        command.withEnvironment("MOXIEROOT", root());
        String goroot = environmentValue("GOROOT");
        if (goroot != null) {
            command.withEnvironment("GOROOT", goroot);
        }
    }

    public static @Nullable String onPath(String name) {
        String path = System.getenv("PATH");
        if (path == null) {
            return null;
        }
        for (String dir : path.split(File.pathSeparator)) {
            if (dir.isBlank()) {
                continue;
            }
            File f = new File(dir, name);
            if (f.canExecute()) {
                return f.getAbsolutePath();
            }
        }
        return null;
    }

    /**
     * A toolchain variable, from the environment or from the file the desktop sets it in.
     *
     * <p>The IDE inherits the environment of whatever started it, which is not the shell and
     * not the user systemd environment. {@code ~/.config/environment.d/*.conf} is where the
     * values actually live on this setup, so it is read as the fallback.
     */
    public static @Nullable String environmentValue(String name) {
        String value = System.getenv(name);
        if (value != null && !value.isBlank()) {
            return value;
        }
        String home = System.getProperty("user.home");
        if (home == null) {
            return null;
        }
        File dir = new File(home, ".config/environment.d");
        File[] files = dir.listFiles();
        if (files == null) {
            return null;
        }
        Arrays.sort(files);
        String found = null;
        for (File f : files) {
            try {
                for (String line : Files.readAllLines(f.toPath())) {
                    String trimmed = line.trim();
                    if (trimmed.startsWith(name + "=")) {
                        found = trimmed.substring(name.length() + 1).trim();
                    }
                }
            } catch (Exception ignored) {
                // A file that cannot be read is not a value.
            }
        }
        return found;
    }
}
