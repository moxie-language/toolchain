package dev.moxie.ij.run;

import com.intellij.execution.configurations.ConfigurationFactory;
import com.intellij.execution.configurations.ConfigurationTypeBase;
import com.intellij.execution.configurations.RunConfiguration;
import com.intellij.openapi.project.Project;
import dev.moxie.ij.MoxieFileType;
import org.jetbrains.annotations.NotNull;

/**
 * One run configuration, two targets. "wasm" transpiles, builds with TinyGo and
 * serves the result; "native" transpiles, builds with the host Go and runs the
 * binary in the run console.
 */
public final class MoxieRunConfigurationType extends ConfigurationTypeBase {
    public MoxieRunConfigurationType() {
        super("MoxieRunConfiguration", "Moxie", "Transpile a Moxie program and run it",
                MoxieFileType.INSTANCE.getIcon());
        addFactory(new Factory(this));
    }

    private static final class Factory extends ConfigurationFactory {
        Factory(ConfigurationTypeBase type) {
            super(type);
        }

        @Override
        public @NotNull RunConfiguration createTemplateConfiguration(@NotNull Project project) {
            return new MoxieRunConfiguration(project, this, "Moxie");
        }

        @Override
        public @NotNull String getId() {
            return "Moxie";
        }
    }
}
