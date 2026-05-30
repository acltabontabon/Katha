package com.katha.app;

import com.katha.config.OllamaConfig;
import com.katha.domain.Katha;
import com.katha.domain.TimeRange;
import com.katha.dto.KathaDTO;
import com.katha.generation.GenerationPipeline;
import com.katha.generation.GenerationProgress;
import com.katha.generation.OllamaGenerateClient;
import com.katha.store.AppSettings;
import com.katha.store.FileSettingsStore;
import java.io.IOException;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Service;
import org.springframework.web.servlet.mvc.method.annotation.SseEmitter;

/**
 * Runs a chapter generation end-to-end and streams progress over SSE (replacing the Wails
 * {@code katha:generation-progress} event). The terminal {@code complete} event carries the saved
 * {@link KathaDTO}. Generation runs on a virtual thread so the request thread is not held.
 */
@Service
public class GenerationService {

    private static final Logger log = LoggerFactory.getLogger(GenerationService.class);

    private final SourceService sources;
    private final GenerationPipeline pipeline;
    private final OllamaGenerateClient ollama;
    private final com.katha.storage.ChapterRepository repository;
    private final FileSettingsStore settingsStore;
    private final OllamaConfig ollamaConfig;

    public GenerationService(SourceService sources, GenerationPipeline pipeline, OllamaGenerateClient ollama,
                             com.katha.storage.ChapterRepository repository, FileSettingsStore settingsStore,
                             OllamaConfig ollamaConfig) {
        this.sources = sources;
        this.pipeline = pipeline;
        this.ollama = ollama;
        this.repository = repository;
        this.settingsStore = settingsStore;
        this.ollamaConfig = ollamaConfig;
    }

    /** Starts generation on a virtual thread, streaming progress to {@code emitter}. */
    public void writeKatha(String preset, String fromIso, String toIso, String mockTheme, SseEmitter emitter) {
        Thread.ofVirtual().name("katha-generation").start(() -> run(preset, fromIso, toIso, mockTheme, emitter));
    }

    private void run(String preset, String fromIso, String toIso, String mockTheme, SseEmitter emitter) {
        AppSettings settings = settingsStore.load();
        String model = settings.modelName != null && !settings.modelName.isBlank()
                ? settings.modelName : ollamaConfig.defaultModel();
        try {
            send(emitter, GenerationProgress.of("fetching_source", "Gathering your development activity…", 8));
            TimeRange range = SourceService.resolveRange(preset, fromIso, toIso);
            SourceService.FetchOutcome fetched = sources.fetchForGeneration(range, mockTheme);

            Katha katha = pipeline.generate(fetched.activities(), fetched.provider(), fetched.host(), range,
                    model, fetched.counts().activity(), p -> send(emitter, p));

            send(emitter, GenerationProgress.of("saving", "Saving your chapter…", 92));
            String id = repository.save(katha, fetched.counts());
            Katha saved = new Katha(id, katha.createdAt(), katha.range(), katha.source(), katha.chapter(),
                    katha.material(), katha.generation(), katha.sourceMetadata());
            KathaDTO dto = DtoMapper.toKathaDTO(saved);

            send(emitter, GenerationProgress.of("unloading", "Releasing the model…", 97));
            ollama.unload(model);

            send(emitter, GenerationProgress.complete(dto));
            emitter.complete();
        } catch (Exception e) {
            log.warn("generation failed: {}", e.getMessage(), e);
            send(emitter, GenerationProgress.failed("Generation failed.", e.getMessage()));
            emitter.complete();
        }
    }

    private void send(SseEmitter emitter, GenerationProgress progress) {
        try {
            emitter.send(progress);
        } catch (IOException | IllegalStateException e) {
            log.debug("SSE send dropped (client gone?): {}", e.getMessage());
        }
    }
}
