package com.katha.generation;

import com.katha.domain.Katha;
import com.katha.domain.RangeFormatting;
import com.katha.domain.RawActivity;
import com.katha.domain.TimeRange;
import com.katha.dto.ChapterNarrativeDTO;
import com.katha.dto.GenerationDTO;
import com.katha.dto.GenerationDiagnosticsDTO;
import com.katha.dto.GenerationStageDiagnosticsDTO;
import com.katha.dto.SourceMetadataDTO;
import com.katha.dto.ChapterMaterialDTO;
import com.katha.material.MaterialBuilder;
import com.katha.material.YearBriefBuilder;
import com.katha.prompt.ChapterPromptBuilder;
import com.katha.quality.ChapterRepair;
import com.katha.quality.ChapterValidator;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.function.Consumer;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.aot.hint.annotation.RegisterReflectionForBinding;
import org.springframework.stereotype.Component;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.json.JsonMapper;

/**
 * Orchestrates one chapter generation: build material from raw activity, build the prompt, call
 * Ollama (via Spring AI) with the structured-output/think fallback, extract+parse the JSON (with one
 * structural-repair retry), validate + repair the title/closing line, and assemble the {@link Katha}
 * aggregate with diagnostics. Ports the core of Go {@code internal/pipeline/generate.go} including the
 * quality-repair pass (validate → targeted repair → re-validate → optional-drop closing).
 */
// ChapterWrapper is parsed from the model's JSON by the hand-built `modelJson` mapper below, which
// Spring AOT cannot see (unlike @RequestBody types). Register it for binding so its record components
// (and the nested ChapterNarrativeDTO graph) survive native compilation.
@Component
@RegisterReflectionForBinding(GenerationPipeline.ChapterWrapper.class)
public class GenerationPipeline {

    private static final Logger log = LoggerFactory.getLogger(GenerationPipeline.class);

    private static final String REPAIR_SYSTEM_PROMPT =
            "You repair malformed JSON. Return only a single valid JSON object that matches the requested "
            + "structure. Do not add commentary, markdown, or code fences. Preserve the original wording and "
            + "content; only fix structural problems (missing braces, quotes, commas, trailing text).";

    private final MaterialBuilder materialBuilder;
    private final ChapterPromptBuilder promptBuilder;
    private final OllamaGenerateClient client;
    private final ChapterValidator validator;
    private final ChapterRepair repair;
    private final YearBriefBuilder yearBrief;

    /** Lenient parser for model output: coerce null primitives to defaults and ignore extra fields. */
    private final JsonMapper modelJson = JsonMapper.builder()
            .disable(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES)
            .disable(DeserializationFeature.FAIL_ON_NULL_FOR_PRIMITIVES)
            .build();

    public GenerationPipeline(MaterialBuilder materialBuilder, ChapterPromptBuilder promptBuilder,
                              OllamaGenerateClient client, ChapterValidator validator, ChapterRepair repair,
                              YearBriefBuilder yearBrief) {
        this.materialBuilder = materialBuilder;
        this.promptBuilder = promptBuilder;
        this.client = client;
        this.validator = validator;
        this.repair = repair;
        this.yearBrief = yearBrief;
    }

    // Package-private (not private) so @RegisterReflectionForBinding on the class can reference it.
    record ChapterWrapper(ChapterNarrativeDTO chapter) {
    }

    public Katha generate(List<RawActivity> activities, String provider, String host, TimeRange range,
                          String model, int activityCount, Consumer<GenerationProgress> onProgress) {
        long started = System.nanoTime();
        String startedAt = Instant.now().toString();

        emit(onProgress, "material_prep", "Analyzing development activity…", 20);
        MaterialBuilder.Result mat = materialBuilder.build(activities, provider);

        emit(onProgress, "prompt_build", "Constructing chapter prompt…", 28);
        String writingMode = RangeFormatting.writingMode(range);
        boolean ytd = "year_to_date".equals(writingMode);
        String rangeLabel = RangeFormatting.label(range.from(), range.to());
        String systemPrompt = promptBuilder.systemPrompt();
        String briefBlock = ytd ? yearBrief.promptBlock(activities, mat, range) : "";
        String userPrompt = promptBuilder.buildUserPrompt(rangeLabel, writingMode, mat.material(), briefBlock);

        emit(onProgress, "generation", "Generating your journal chapter…", 40);
        String schema = ChapterSchemas.chapterFormat(ytd);
        OllamaGenerateClient.Outcome outcome = client.generate(model, systemPrompt, userPrompt, schema,
                OllamaGenerateClient.Profile.NARRATIVE);

        ChapterNarrativeDTO chapter = parseChapter(outcome.rawText());
        boolean repaired = false;
        if (chapter == null) {
            emit(onProgress, "repair:json", "Repairing JSON structure…", 70);
            repaired = true;
            String repairUser = "Repair this into valid JSON for the chapter object:\n\n" + outcome.rawText();
            OllamaGenerateClient.Outcome repair = client.generate(model, REPAIR_SYSTEM_PROMPT, repairUser, schema,
                    OllamaGenerateClient.Profile.REPAIR);
            chapter = parseChapter(repair.rawText());
        }
        if (chapter == null) {
            throw new GenerationException("Model did not return parseable chapter JSON.");
        }

        emit(onProgress, "validation", "Validating grounded writing…", 85);
        chapter = normalize(chapter);

        // --- content quality: validate → targeted repair → re-validate → optional-drop closing ---
        ChapterMaterialDTO material = mat.material();
        ChapterValidator.Issues issues = validator.validate(chapter, material, writingMode);
        List<String> reasonsBefore = issues.flatten();
        List<String> repairedFields = new ArrayList<>();
        List<String> dropped = new ArrayList<>();
        boolean contentRepairAttempted = false;

        if (!issues.title().isEmpty()) {
            contentRepairAttempted = true;
            emit(onProgress, "repair:title", "Refining chapter title…", 88);
            var newTitle = repair.repairTitle(model, chapter, issues.title(), writingMode, rangeLabel);
            if (newTitle.isPresent()) {
                chapter = withTitle(chapter, newTitle.get());
                repairedFields.add("title");
            }
            issues = validator.validate(chapter, material, writingMode);
        }
        if (!issues.closingLine().isEmpty()) {
            contentRepairAttempted = true;
            emit(onProgress, "repair:content", "Refining the line to keep…", 90);
            var res = repair.repairClosing(model, chapter, issues.closingLine(), writingMode, rangeLabel, material);
            if (res.ok()) {
                chapter = withClosing(chapter, res.closingLine());
                repairedFields.add("closingLine");
            }
            // Re-validate; closingLine is optional — drop it if it still fails.
            issues = validator.validate(chapter, material, writingMode);
            if (!issues.closingLine().isEmpty()) {
                chapter = withClosing(chapter, null);
                dropped.add("closingLine");
                issues = validator.validate(chapter, material, writingMode);
            }
        }
        List<String> reasonsAfter = issues.flatten();

        long durationMs = (System.nanoTime() - started) / 1_000_000;
        var stage1 = new GenerationStageDiagnosticsDTO("chapter", startedAt, durationMs, userPrompt.length(),
                200, "", "", "", outcome.attempt() > 1, Math.max(0, outcome.attempt() - 1), "success",
                null, mat.source().scannedSources(), null, null,
                String.valueOf(ModelJsonExtractor.hadThinking(outcome.rawText())), null, null);
        var diagnostics = GenerationDiagnosticsDTO.core(
                "ollama", model, "", startedAt, durationMs, activityCount, mat.source().scannedSources(),
                userPrompt.length(), Math.max(0, outcome.attempt() - 1), "success", List.of(stage1), stage1,
                repaired ? Boolean.TRUE : null);
        if (contentRepairAttempted) {
            diagnostics = diagnostics.withContentRepair(true, repairedFields, reasonsBefore, reasonsAfter, dropped);
        }
        var generation = new GenerationDTO("ollama", model, "reflective", diagnostics);

        SourceMetadataDTO meta = new SourceMetadataDTO(provider, host == null ? "" : host, null);
        return new Katha(null, Instant.now(), range, mat.source(), chapter, mat.material(), generation, meta);
    }

    private ChapterNarrativeDTO parseChapter(String rawText) {
        String json = ModelJsonExtractor.extract(rawText);
        if (json.isEmpty()) {
            log.info("no JSON extracted; raw len={} preview={}", rawText == null ? 0 : rawText.length(),
                    rawText == null ? "" : rawText.substring(0, Math.min(rawText.length(), 600)).replace("\n", "\\n"));
            return null;
        }
        try {
            ChapterWrapper w = modelJson.readValue(json, ChapterWrapper.class);
            return w != null ? w.chapter() : null;
        } catch (Exception e) {
            log.info("chapter JSON parse failed: {}", e.getMessage());
            return null;
        }
    }

    private static ChapterNarrativeDTO withTitle(ChapterNarrativeDTO c, String title) {
        return new ChapterNarrativeDTO(c.number(), title, c.openingLine(), c.body(), c.closingLine(), c.tags(),
                c.carryForward());
    }

    private static ChapterNarrativeDTO withClosing(ChapterNarrativeDTO c, String closing) {
        return new ChapterNarrativeDTO(c.number(), c.title(), c.openingLine(), c.body(), closing, c.tags(),
                c.carryForward());
    }

    private static ChapterNarrativeDTO normalize(ChapterNarrativeDTO c) {
        int number = c.number() <= 0 ? 1 : c.number();
        String closing = c.closingLine() == null ? null : c.closingLine().strip();
        if (closing != null && closing.isEmpty()) {
            closing = null;
        }
        return new ChapterNarrativeDTO(number, c.title(), c.openingLine(), c.body(), closing, c.tags(), c.carryForward());
    }

    private static void emit(Consumer<GenerationProgress> onProgress, String stage, String label, int pct) {
        if (onProgress != null) {
            onProgress.accept(GenerationProgress.of(stage, label, pct));
        }
    }
}
