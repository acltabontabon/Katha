package com.katha.app;

import com.katha.config.OllamaConfig;
import com.katha.dto.LocalAIDiagnosticsDTO;
import com.katha.dto.LocalWriterStatusDTO;
import com.katha.dto.SetupStatusDTO;
import com.katha.generation.OllamaGenerateClient;
import com.katha.ollama.OllamaProbe;
import com.katha.store.AppSettings;
import com.katha.store.FileSettingsStore;
import java.awt.Desktop;
import java.net.URI;
import java.time.Duration;
import java.time.Instant;
import java.util.List;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.ai.ollama.api.OllamaApi;
import org.springframework.stereotype.Service;

/**
 * Local-AI (Ollama) setup + status. Builds the status/diagnostics DTOs from {@link OllamaProbe},
 * and drives a best-effort setup (launch, pull model, test). Process-launch and install steps use
 * {@link ProcessBuilder}; model listing/pull go through Spring AI's {@link OllamaApi}.
 *
 * <p>Simplified vs. Go: {@code runSetup} runs synchronously and returns the final status rather than
 * streaming setup-progress events.
 */
@Service
public class SetupService {

    private static final Logger log = LoggerFactory.getLogger(SetupService.class);

    private final OllamaProbe probe;
    private final OllamaApi ollamaApi;
    private final OllamaGenerateClient ollama;
    private final FileSettingsStore settingsStore;
    private final OllamaConfig config;
    private final boolean macos = System.getProperty("os.name", "").toLowerCase().contains("mac");

    public SetupService(OllamaProbe probe, OllamaApi ollamaApi, OllamaGenerateClient ollama,
                        FileSettingsStore settingsStore, OllamaConfig config) {
        this.probe = probe;
        this.ollamaApi = ollamaApi;
        this.ollama = ollama;
        this.settingsStore = settingsStore;
        this.config = config;
    }

    public SetupStatusDTO getSetupStatus() {
        return buildStatus(probe.probe(), settingsStore.load(), "", "", "");
    }

    public LocalWriterStatusDTO checkLocalWriter() {
        OllamaProbe.Result r = probe.probe();
        AppSettings s = settingsStore.load();
        String model = modelName(s);
        boolean modelPresent = r.modelPresent(model);
        String readiness = r.apiReachable() ? (modelPresent ? "ready" : "model_missing") : "not_running";
        var diag = new LocalAIDiagnosticsDTO(
                r.apiReachable(), r.apiReachable() ? "reachable" : "unreachable", probe.endpoint(), r.apiError(),
                r.desktopAppFound(), r.desktopAppPath(), r.cliFound(), r.cliPath(), r.cliFound() ? "found" : "missing",
                List.of(), model, r.installedModels(), modelPresent, modelPresent ? "available" : "missing",
                readiness, r.apiReachable() && modelPresent, macos && !r.cliFound() && !r.desktopAppFound(),
                (r.cliFound() || r.desktopAppFound()) && !r.apiReachable(), r.apiReachable() && !modelPresent,
                Instant.now().toString(), System.getProperty("os.name", ""), "");
        return new LocalWriterStatusDTO(
                "ollama", readiness, probe.endpoint(), r.apiReachable(), diag.apiServerStatus(), r.apiError(),
                r.cliFound() || r.desktopAppFound(), r.apiReachable(), r.cliFound(), r.cliPath(),
                r.cliFound() ? "found" : "missing", r.desktopAppFound(), r.desktopAppPath(), List.of(),
                modelPresent, modelPresent, modelPresent ? "available" : "missing", model, r.installedModels(),
                r.apiReachable() && modelPresent, diag.canInstall(), diag.canStart(), diag.canPullModel(),
                "", Instant.now().toString(), diag);
    }

    /** Backwards-compatible synchronous setup (no progress streaming). */
    public SetupStatusDTO runSetup(String modelName) {
        return runSetup(modelName, null);
    }

    /**
     * Drives setup (launch → pull model → test), emitting intermediate {@link SetupStatusDTO} updates
     * to {@code onProgress} (model-pull download progress included) and returning the final status.
     */
    public SetupStatusDTO runSetup(String modelName, java.util.function.Consumer<SetupStatusDTO> onProgress) {
        AppSettings s = settingsStore.load();
        String model = (modelName == null || modelName.isBlank()) ? modelName(s) : modelName.trim();

        OllamaProbe.Result r = probe.probe();
        emit(onProgress, step(r, s, "Checking Ollama", "Checking local AI…"));
        if (!r.apiReachable() && macos && r.desktopAppFound()) {
            emit(onProgress, step(r, s, "Starting Ollama", "Starting the Ollama app…"));
            launch("open", "-a", "Ollama");
            r = waitForReachable(Duration.ofSeconds(20));
        } else if (!r.apiReachable() && r.cliFound()) {
            emit(onProgress, step(r, s, "Starting Ollama", "Starting ollama serve…"));
            launch(r.cliPath(), "serve");
            r = waitForReachable(Duration.ofSeconds(20));
        }
        if (!r.apiReachable()) {
            SetupStatusDTO fail = buildStatus(r, s, "Ollama is not running.", "not_reachable",
                    "Start the Ollama app, then run setup again.");
            emit(onProgress, fail);
            return fail;
        }
        if (!r.modelPresent(model)) {
            emit(onProgress, downloadStatus(r, s, model, "Downloading model…", 0, 0, "starting"));
            try {
                final OllamaProbe.Result rr = r;
                ollamaApi.pullModel(new OllamaApi.PullModelRequest(model))
                        .doOnNext(p -> emit(onProgress, downloadStatus(rr, s, model, "Downloading model…",
                                p.completed() == null ? 0 : p.completed(), p.total() == null ? 0 : p.total(),
                                p.status() == null ? "" : p.status())))
                        .blockLast(Duration.ofMinutes(30));
            } catch (Exception e) {
                log.warn("model pull failed: {}", e.getMessage());
                r = probe.probe();
                SetupStatusDTO fail = buildStatus(r, s, "Couldn't download model " + model + ".",
                        "model_pull_failed", e.getMessage());
                emit(onProgress, fail);
                return fail;
            }
            r = probe.probe();
        }
        emit(onProgress, step(r, s, "Running test", "Testing the model…"));
        SetupStatusDTO test = runModelTest(model);
        if (test.testPassed()) {
            s.localAIReady = true;
            s.setupCompleted = true;
            s.modelName = model;
            s.lastLocalAIReadyAt = Instant.now().toString();
            s.lastLocalAIReadyModel = model;
            settingsStore.save(s);
        }
        emit(onProgress, test);
        return test;
    }

    private void emit(java.util.function.Consumer<SetupStatusDTO> onProgress, SetupStatusDTO status) {
        if (onProgress != null) {
            onProgress.accept(status);
        }
    }

    private SetupStatusDTO step(OllamaProbe.Result r, AppSettings s, String currentStep, String progressMessage) {
        SetupStatusDTO b = buildStatus(r, s, "", "", "");
        return withStep(b, currentStep, progressMessage, 0, 0, "");
    }

    private SetupStatusDTO downloadStatus(OllamaProbe.Result r, AppSettings s, String model, String progressMessage,
                                          long completed, long total, String last) {
        SetupStatusDTO b = buildStatus(r, s, "", "", "");
        return withStep(b, "Downloading model", progressMessage, completed, total, last);
    }

    private static SetupStatusDTO withStep(SetupStatusDTO b, String currentStep, String progressMessage,
                                           long completed, long total, String last) {
        return new SetupStatusDTO(b.installed(), b.running(), b.modelAvailable(), b.testPassed(), b.testPreview(),
                currentStep, b.errorMessage(), b.actionableMessage(), b.details(), b.errorCode(), progressMessage,
                b.suggestedActions(), b.canOpenOllama(), b.setupCompleted(), b.modelName(), b.needsOnboarding(),
                b.isAutoStart(), b.localAIReady(), b.githubConnected(), b.gitlabConnected(), b.selectedDefaultRange(),
                b.githubUsername(), b.githubAvatarUrl(), b.gitlabUsername(), b.gitlabAvatarUrl(),
                b.sampleActivityCount(), b.accessibleReposCount(), completed, total, last);
    }

    public SetupStatusDTO runModelTest() {
        return runModelTest(modelName(settingsStore.load()));
    }

    private SetupStatusDTO runModelTest(String model) {
        OllamaProbe.Result r = probe.probe();
        AppSettings s = settingsStore.load();
        String preview;
        boolean passed;
        try {
            preview = ollama.plainGenerate(model,
                    "Write one short, grounded sentence about a productive coding day. Plain English. No filler.").trim();
            passed = !preview.isBlank();
        } catch (Exception e) {
            return buildStatus(r, s, "Model test failed.", "test_failed", e.getMessage());
        }
        SetupStatusDTO base = buildStatus(r, s, "", "", "");
        return new SetupStatusDTO(base.installed(), base.running(), base.modelAvailable(), passed, preview,
                "Completed", "", "", "", "", "", base.suggestedActions(), base.canOpenOllama(), base.setupCompleted(),
                model, base.needsOnboarding(), base.isAutoStart(), base.localAIReady(), base.githubConnected(),
                base.gitlabConnected(), base.selectedDefaultRange(), base.githubUsername(), base.githubAvatarUrl(),
                base.gitlabUsername(), base.gitlabAvatarUrl(), base.sampleActivityCount(), base.accessibleReposCount(),
                base.downloadCompleted(), base.downloadTotal(), base.downloadLastStatus());
    }

    public void setSelectedDefaultRange(String range) {
        AppSettings s = settingsStore.load();
        s.selectedDefaultRange = range == null ? "" : range.trim();
        settingsStore.save(s);
    }

    public void setWriterModel(String model) {
        AppSettings s = settingsStore.load();
        s.modelName = model == null ? "" : model.trim();
        settingsStore.save(s);
    }

    public void openGitHubTokenSettings() {
        browse("https://github.com/settings/tokens");
    }

    // ---- helpers -----------------------------------------------------------

    private SetupStatusDTO buildStatus(OllamaProbe.Result r, AppSettings s, String errorMessage, String errorCode,
                                       String actionable) {
        String model = modelName(s);
        boolean modelAvailable = r.modelPresent(model);
        boolean installed = r.cliFound() || r.desktopAppFound() || r.apiReachable();
        boolean localAIReady = r.apiReachable() && modelAvailable;
        return new SetupStatusDTO(
                installed, r.apiReachable(), modelAvailable, false, "", "", errorMessage, actionable, "",
                errorCode, "", List.of(), macos, s.setupCompleted, model, !s.setupCompleted, false,
                localAIReady, s.githubConnected, s.gitlabConnected,
                s.selectedDefaultRange == null ? "" : s.selectedDefaultRange,
                s.githubUsername == null ? "" : s.githubUsername,
                s.githubAvatarUrl == null ? "" : s.githubAvatarUrl,
                emptyToNull(s.gitlabUsername), emptyToNull(s.gitlabAvatarUrl), 0, 0, 0, 0, "");
    }

    private OllamaProbe.Result waitForReachable(Duration timeout) {
        long deadline = System.nanoTime() + timeout.toNanos();
        OllamaProbe.Result r = probe.probe();
        while (!r.apiReachable() && System.nanoTime() < deadline) {
            try {
                Thread.sleep(750);
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                break;
            }
            r = probe.probe();
        }
        return r;
    }

    private void launch(String... cmd) {
        try {
            new ProcessBuilder(cmd).redirectOutput(ProcessBuilder.Redirect.DISCARD)
                    .redirectError(ProcessBuilder.Redirect.DISCARD).start();
        } catch (Exception e) {
            log.warn("launch {} failed: {}", String.join(" ", cmd), e.getMessage());
        }
    }

    private void browse(String url) {
        // The UI now opens external links directly from the renderer; this server-side fallback is
        // best-effort. Catch Throwable, not Exception: in the GraalVM native image java.awt has no
        // backing library and Desktop touches it via an UnsatisfiedLinkError (an Error), which would
        // otherwise escape as a 500.
        try {
            if (Desktop.isDesktopSupported() && Desktop.getDesktop().isSupported(Desktop.Action.BROWSE)) {
                Desktop.getDesktop().browse(URI.create(url));
            }
        } catch (Throwable e) {
            log.warn("browse {} failed: {}", url, e.getMessage());
        }
    }

    private String modelName(AppSettings s) {
        return s.modelName != null && !s.modelName.isBlank() ? s.modelName : config.defaultModel();
    }

    private static String emptyToNull(String s) {
        return s == null || s.isBlank() ? null : s;
    }
}
