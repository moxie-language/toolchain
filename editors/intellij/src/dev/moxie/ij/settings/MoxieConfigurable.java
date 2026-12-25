package dev.moxie.ij.settings;

import com.intellij.openapi.options.SearchableConfigurable;
import com.intellij.ui.components.JBTextField;
import com.intellij.util.ui.FormBuilder;
import com.intellij.util.ui.JBUI;
import dev.moxie.ij.run.MoxieSettings;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import javax.swing.JComponent;
import javax.swing.JLabel;
import javax.swing.JPanel;
import java.awt.FlowLayout;

/**
 * Settings > Languages &amp; Frameworks > Moxie.
 *
 * <p>The plugin shipped with the settings object and no page for it, so the only
 * way to point the tool at a local mxtogo, TinyGo or a Go 1.26 toolchain was to
 * write moxie.xml by hand. Empty means the documented default: mxtogo, tinygo
 * and moxiefmt are searched for in ~/.local/bin, /usr/local/bin, /usr/bin and
 * /bin, MOXIEROOT defaults to ~/moxie/git.smesh.lol/moxie, and the wasm shim is
 * taken from MOXIEROOT.
 */
public final class MoxieConfigurable implements SearchableConfigurable {
    private JBTextField mxtogoPath;
    private JBTextField moxieRoot;
    private JBTextField tinygoPath;
    private JBTextField goBinDir;
    private JBTextField wasmShim;
    private JBTextField moxiefmtPath;
    private JPanel panel;

    @Override
    public @NotNull String getId() {
        return "dev.moxie.ij.settings";
    }

    @Override
    public @NotNull String getDisplayName() {
        return "Moxie";
    }

    @Override
    public @Nullable JComponent createComponent() {
        mxtogoPath = new JBTextField();
        moxieRoot = new JBTextField();
        tinygoPath = new JBTextField();
        goBinDir = new JBTextField();
        wasmShim = new JBTextField();
        moxiefmtPath = new JBTextField();

        FormBuilder b = FormBuilder.createFormBuilder()
                .addLabeledComponent("mxtogo (transpiler)", mxtogoPath)
                .addLabeledComponent("MOXIEROOT (Moxie source tree)", moxieRoot)
                .addLabeledComponent("tinygo", tinygoPath)
                .addLabeledComponent("Go 1.26 bin directory (TinyGo needs it)", goBinDir)
                .addLabeledComponent("wasm JS shim (moxie.js)", wasmShim)
                .addLabeledComponent("moxiefmt (reformatter)", moxiefmtPath)
                .addComponent(hint("Empty means the default: the tools are looked up in "
                        + "~/.local/bin, /usr/local/bin, /usr/bin and /bin."))
                .addComponent(hint("mxtogo must be built with the patched GOROOT "
                        + "(legacy/build.sh then legacy/cmd/mxtogo/build.sh); a stock "
                        + "`go build` reports \"undefined: push\"."))
                .addComponent(hint("The Go bin directory is used for TinyGo only: mxtogo embeds "
                        + "the go/types of the toolchain that built it and refuses a newer Go."));
        panel = b.getPanel();
        panel.setBorder(JBUI.Borders.empty(8));
        reset();
        return panel;
    }

    private static JComponent hint(String text) {
        JPanel p = new JPanel(new FlowLayout(FlowLayout.LEFT, 0, 0));
        JLabel l = new JLabel(text);
        l.setForeground(JBUI.CurrentTheme.ContextHelp.FOREGROUND);
        p.add(l);
        return p;
    }

    @Override
    public boolean isModified() {
        MoxieSettings.Settings s = state();
        return !eq(mxtogoPath, s.mxtogoPath)
                || !eq(moxieRoot, s.moxieRoot)
                || !eq(tinygoPath, s.tinygoPath)
                || !eq(goBinDir, s.goBinDir)
                || !eq(wasmShim, s.wasmShim)
                || !eq(moxiefmtPath, s.moxiefmtPath);
    }

    @Override
    public void apply() {
        MoxieSettings.Settings s = state();
        s.mxtogoPath = text(mxtogoPath);
        s.moxieRoot = text(moxieRoot);
        s.tinygoPath = text(tinygoPath);
        s.goBinDir = text(goBinDir);
        s.wasmShim = text(wasmShim);
        s.moxiefmtPath = text(moxiefmtPath);
    }

    @Override
    public void reset() {
        if (mxtogoPath == null) {
            return;
        }
        MoxieSettings.Settings s = state();
        mxtogoPath.setText(s.mxtogoPath);
        moxieRoot.setText(s.moxieRoot);
        tinygoPath.setText(s.tinygoPath);
        goBinDir.setText(s.goBinDir);
        wasmShim.setText(s.wasmShim);
        moxiefmtPath.setText(s.moxiefmtPath);
    }

    private static MoxieSettings.Settings state() {
        return MoxieSettings.getInstance().getState();
    }

    private static String text(JBTextField f) {
        return f == null ? "" : f.getText().trim();
    }

    private static boolean eq(JBTextField f, String value) {
        String v = value == null ? "" : value;
        return text(f).equals(v);
    }
}
