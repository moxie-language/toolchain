package dev.moxie.ij.run;

import com.intellij.execution.ExecutionException;
import com.intellij.execution.Executor;
import com.intellij.execution.configurations.CommandLineState;
import com.intellij.execution.configurations.ConfigurationFactory;
import com.intellij.execution.configurations.RunConfigurationBase;
import com.intellij.execution.configurations.RunProfileState;
import com.intellij.execution.configurations.RunConfigurationOptions;
import com.intellij.execution.configurations.RuntimeConfigurationError;
import com.intellij.execution.process.ProcessHandler;
import com.intellij.execution.process.ProcessHandlerFactory;
import com.intellij.execution.runners.ExecutionEnvironment;
import com.intellij.execution.ui.ConsoleView;
import com.intellij.execution.ui.ConsoleViewContentType;
import com.intellij.execution.ui.ExecutionConsole;
import com.intellij.openapi.options.SettingsEditor;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.util.NlsContexts;
import com.intellij.ui.components.JBCheckBox;
import com.intellij.ui.components.JBTextField;
import com.intellij.util.ui.FormBuilder;
import com.intellij.util.xmlb.XmlSerializer;
import org.jdom.Element;
import org.jetbrains.annotations.NotNull;
import org.jetbrains.annotations.Nullable;

import javax.swing.JComponent;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;

/**
 * The run configuration.
 *
 * <p>Build and run are one shell script, because the transpiler, the Go
 * toolchain and TinyGo are three programs whose only contract is exit codes and
 * files on disk. On wasm the script also copies the JS shim next to the wasm and
 * the IDE serves the directory; there is no second server process to leak.
 */
public final class MoxieRunConfiguration extends RunConfigurationBase<RunConfigurationOptions> {
    public static final class State {
        public String programDir = "";
        public String outputDir = "";
        public String target = "wasm";
        public int port = 8080;
        public boolean openBrowser = true;
    }

    private State state = new State();

    public MoxieRunConfiguration(Project project, ConfigurationFactory factory, String name) {
        super(project, factory, name);
    }

    public State state() {
        return state;
    }

    @Override
    public @NotNull SettingsEditor<? extends com.intellij.execution.configurations.RunConfiguration> getConfigurationEditor() {
        return new Editor();
    }

    // RunConfigurationBase persists its OPTIONS object, and the fields a user
    // types into this configuration live in `state`, which is not part of it.
    // Without these two overrides the program directory, the target and the port
    // were gone the moment the IDE restarted, and the configuration then failed
    // checkConfiguration with "Set the Moxie program directory".
    @Override
    public void writeExternal(@NotNull Element element) {
        super.writeExternal(element);
        XmlSerializer.serializeInto(state, element);
    }

    @Override
    public void readExternal(@NotNull Element element) {
        super.readExternal(element);
        XmlSerializer.deserializeInto(state, element);
    }

    @Override
    public void checkConfiguration() throws RuntimeConfigurationError {
        if (state.programDir == null || state.programDir.isBlank()) {
            throw new RuntimeConfigurationError("Set the Moxie program directory");
        }
        if (!Files.isDirectory(Path.of(state.programDir))) {
            throw new RuntimeConfigurationError("Not a directory: " + state.programDir);
        }
    }

    @Override
    public @Nullable RunProfileState getState(@NotNull Executor executor,
                                              @NotNull ExecutionEnvironment environment) {
        return new StateRunner(environment, script());
    }

    /** The build script. One command string, so the console shows what ran. */
    private String script() {
        MoxieSettings s = MoxieSettings.getInstance();
        String out = state.outputDir == null || state.outputDir.isBlank()
                ? Path.of(state.programDir, "out").toString()
                : state.outputDir;
        StringBuilder b = new StringBuilder();
        b.append("set -e\n");
        b.append("export MOXIEROOT=").append(q(s.moxieRoot())).append('\n');
        b.append("export MOXIEPATH=$MOXIEROOT/tests/mxtogo/moxiepath\n");
        // The Go bin directory goes on PATH for TINYGO ONLY. mxtogo embeds the
        // go/types of the toolchain that built it and reads the version of the
        // `go` on PATH; a newer one makes it refuse every package with "requires
        // newer Go version". TinyGo 0.45 needs 1.26 while mxtogo is built with
        // the 1.25.3 the go/types patch targets, so the two cannot share PATH.
        String tinygoCmd = q(s.tinygo());
        if (!s.goBinDir().isBlank()) {
            tinygoCmd = "PATH=" + q(s.goBinDir()) + ":$PATH " + tinygoCmd;
        }
        b.append("cd ").append(q(state.programDir)).append('\n');
        if ("native".equals(state.target)) {
            // mxtogo build keeps a transpiled-source cache keyed on the input
            // closure: an unchanged program costs one `go build` (0.2 s) instead
            // of a full transpile, and a one-file edit recompiles only what
            // changed. The emitted Go lives in the cache's work directory, so
            // the program directory no longer fills with generated source.
            b.append(q(s.mxtogo())).append(" build -o ").append(q(out + "/prog")).append(" .\n");
            b.append(q(out + "/prog")).append('\n');
        } else {
            b.append(q(s.mxtogo())).append(" emit -o ").append(q(out)).append(" .\n");
            b.append("cd ").append(q(out)).append('\n');
            b.append(tinygoCmd)
                    // wasm has no threads scheduler; TinyGo rejects the flag on
                    // this target, so it is native-only.
                    .append(" build -target=wasm -o ./app.wasm .\n");
            b.append("cp ").append(q(s.wasmShim())).append(" ./moxie.js\n");
            // wasm_exec.js ships with TinyGo; take the one matching the toolchain.
            b.append("exec_path=$(").append(tinygoCmd).append(" env TINYGOROOT 2>/dev/null || true)\n");
            b.append("if [ -n \"$exec_path\" ] && [ -f \"$exec_path/targets/wasm_exec.js\" ]; then\n");
            b.append("  cp \"$exec_path/targets/wasm_exec.js\" ./wasm_exec.js\n");
            b.append("fi\n");
        }
        return b.toString();
    }

    private static String q(String s) {
        return "'" + s.replace("'", "'\\''") + "'";
    }

    private final class StateRunner extends CommandLineState {
        private final String script;
        private MoxieWasmServer server;

        StateRunner(ExecutionEnvironment environment, String script) {
            super(environment);
            this.script = script;
        }

        @Override
        protected @NotNull ProcessHandler startProcess() throws ExecutionException {
            if (!"native".equals(state.target)) {
                try {
                    Path out = state.outputDir == null || state.outputDir.isBlank()
                            ? Path.of(state.programDir, "out")
                            : Path.of(state.outputDir);
                    Files.createDirectories(out);
                    // The server starts before the build so the port is claimed
                    // once; a page loaded during the build gets a 404 for the
                    // wasm, which is the correct signal to wait.
                    server = new MoxieWasmServer(out,
                            Path.of(MoxieSettings.getInstance().wasmShim()), state.port);
                    server.start();
                    System.out.println("moxie dev server: " + server.url());
                    if (state.openBrowser) {
                        com.intellij.ide.BrowserUtil.browse(server.url());
                    }
                } catch (Exception e) {
                    throw new ExecutionException("cannot start the dev server: " + e.getMessage(), e);
                }
            }
            var handler = ProcessHandlerFactory.getInstance()
                    .createColoredProcessHandler(new com.intellij.execution.configurations.GeneralCommandLine()
                            .withExePath("/bin/sh")
                            .withParameters("-c", script)
                            .withWorkDirectory(state.programDir)
                            .withCharset(java.nio.charset.StandardCharsets.UTF_8));
            handler.addProcessListener(new com.intellij.execution.process.ProcessListener() {
                @Override
                public void processTerminated(@NotNull com.intellij.execution.process.ProcessEvent event) {
                    if (server != null) {
                        server.stop();
                    }
                }
            });
            return handler;
        }
    }

    private final class Editor extends SettingsEditor<MoxieRunConfiguration> {
        private final JBTextField programDir = new JBTextField();
        private final JBTextField outputDir = new JBTextField();
        private final JBTextField target = new JBTextField();
        private final JBTextField port = new JBTextField();
        private final JBCheckBox openBrowser = new JBCheckBox("Open the browser on start");

        @Override
        protected void resetEditorFrom(@NotNull MoxieRunConfiguration c) {
            programDir.setText(c.state.programDir);
            outputDir.setText(c.state.outputDir);
            target.setText(c.state.target);
            port.setText(Integer.toString(c.state.port));
            openBrowser.setSelected(c.state.openBrowser);
        }

        @Override
        protected void applyEditorTo(@NotNull MoxieRunConfiguration c) {
            c.state.programDir = programDir.getText().trim();
            c.state.outputDir = outputDir.getText().trim();
            c.state.target = target.getText().trim().isEmpty() ? "wasm" : target.getText().trim();
            try {
                c.state.port = Integer.parseInt(port.getText().trim());
            } catch (NumberFormatException e) {
                c.state.port = 8080;
            }
            c.state.openBrowser = openBrowser.isSelected();
        }

        @Override
        protected @NotNull JComponent createEditor() {
            return FormBuilder.createFormBuilder()
                    .addLabeledComponent("Program directory", programDir)
                    .addLabeledComponent("Output directory", outputDir)
                    .addLabeledComponent("Target (wasm or native)", target)
                    .addLabeledComponent("Dev server port (wasm)", port)
                    .addComponent(openBrowser)
                    .getPanel();
        }
    }
}
