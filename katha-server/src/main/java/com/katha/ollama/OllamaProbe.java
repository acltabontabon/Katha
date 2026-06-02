package com.katha.ollama;

import com.katha.config.OllamaConfig;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.Optional;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.ai.ollama.api.OllamaApi;
import org.springframework.stereotype.Component;

/**
 * Lightweight Ollama readiness probe. Uses Spring AI's {@link OllamaApi#listModels()} for
 * reachability + installed models (replacing the raw {@code /api/tags} call), and filesystem checks
 * for the CLI / desktop app (macOS). Ports the detection essentials of Go {@code internal/ollama}.
 */
@Component
public class OllamaProbe {

    private static final Logger log = LoggerFactory.getLogger(OllamaProbe.class);

    private final OllamaApi ollamaApi;
    private final OllamaConfig config;
    private final boolean macos = System.getProperty("os.name", "").toLowerCase(Locale.ROOT).contains("mac");

    public OllamaProbe(OllamaApi ollamaApi, OllamaConfig config) {
        this.ollamaApi = ollamaApi;
        this.config = config;
    }

    public record Result(boolean apiReachable, String apiError, List<String> installedModels,
                         boolean cliFound, String cliPath, boolean desktopAppFound, String desktopAppPath) {

        public boolean modelPresent(String model) {
            if (model == null || model.isBlank()) {
                return false;
            }
            String want = model.toLowerCase(Locale.ROOT);
            for (String m : installedModels) {
                String have = m.toLowerCase(Locale.ROOT);
                if (have.equals(want) || have.startsWith(want) || have.startsWith(want + ":")) {
                    return true;
                }
            }
            return false;
        }
    }

    public Result probe() {
        boolean reachable = false;
        String error = "";
        List<String> models = new ArrayList<>();
        try {
            OllamaApi.ListModelResponse resp = ollamaApi.listModels();
            reachable = true;
            if (resp != null && resp.models() != null) {
                resp.models().forEach(m -> models.add(m.name()));
            }
        } catch (Exception e) {
            error = e.getMessage();
            log.debug("ollama not reachable: {}", error);
        }
        Optional<String> cli = findCli();
        Optional<String> app = findDesktopApp();
        return new Result(reachable, error, models, cli.isPresent(), cli.orElse(""),
                app.isPresent(), app.orElse(""));
    }

    public String endpoint() {
        return config.baseUrl();
    }

    public String expectedModel() {
        return config.defaultModel();
    }

    private Optional<String> findCli() {
        // PATH lookup
        String path = System.getenv("PATH");
        if (path != null) {
            for (String dir : path.split(":")) {
                Path candidate = Paths.get(dir, "ollama");
                if (Files.isExecutable(candidate)) {
                    return Optional.of(candidate.toString());
                }
            }
        }
        if (macos) {
            for (String p : List.of("/opt/homebrew/bin/ollama", "/usr/local/bin/ollama")) {
                if (Files.isExecutable(Paths.get(p))) {
                    return Optional.of(p);
                }
            }
        }
        return Optional.empty();
    }

    private Optional<String> findDesktopApp() {
        if (macos) {
            Path app = Paths.get("/Applications/Ollama.app");
            if (Files.exists(app)) {
                return Optional.of(app.toString());
            }
        }
        return Optional.empty();
    }
}
