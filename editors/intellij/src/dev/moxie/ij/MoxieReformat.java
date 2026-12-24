package dev.moxie.ij;

import com.intellij.openapi.application.ApplicationManager;
import com.intellij.openapi.diagnostic.Logger;
import dev.moxie.ij.run.MoxieSettings;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import java.util.concurrent.TimeUnit;

/**
 * Runs {@code moxiefmt} over a source text.
 *
 * <p>The tool is external on purpose: the formatter is a Moxie program that
 * must agree with the compiler's parser, and the IDE has neither. A temp file
 * carries the text in and out, because the tool's contract is "rewrite this file
 * in place" and a formatter that also has a stdin mode is a second contract to
 * keep in sync.
 */
public final class MoxieReformat {
    private static final Logger LOG = Logger.getInstance(MoxieReformat.class);

    private MoxieReformat() {}

    /** Reformatted text, or null when the tool is absent or fails. */
    public static String reformat(String text) {
        String tool = MoxieSettings.getInstance().moxiefmt();
        if (tool == null || tool.isBlank()) return null;
        Path tmp = null;
        try {
            tmp = Files.createTempFile("moxiefmt", ".mx");
            Files.writeString(tmp, text, StandardCharsets.UTF_8);
            Process p = new ProcessBuilder(List.of(tool, "-w", tmp.toString()))
                    .redirectErrorStream(true)
                    .start();
            String out = new String(p.getInputStream().readAllBytes(), StandardCharsets.UTF_8);
            if (!p.waitFor(30, TimeUnit.SECONDS)) {
                p.destroyForcibly();
                LOG.warn("moxiefmt timed out");
                return null;
            }
            if (p.exitValue() != 0) {
                LOG.warn("moxiefmt failed: " + out);
                return null;
            }
            return Files.readString(tmp, StandardCharsets.UTF_8);
        } catch (IOException | InterruptedException e) {
            LOG.warn("moxiefmt: " + e.getMessage());
            return null;
        } finally {
            if (tmp != null) {
                try {
                    Files.deleteIfExists(tmp);
                } catch (IOException ignored) {
                    // A leftover temp file is not worth failing a reformat over.
                }
            }
        }
    }

    public static boolean available() {
        String tool = MoxieSettings.getInstance().moxiefmt();
        return tool != null && !tool.isBlank() && Files.isExecutable(Path.of(tool));
    }

    /** True while the platform is in a write action; callers check this before editing. */
    public static boolean canWrite(com.intellij.psi.PsiFile file) {
        return file != null && file.isValid() && !ApplicationManager.getApplication().isWriteAccessAllowed();
    }
}
