package com.katha.generation;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.ai.chat.messages.SystemMessage;
import org.springframework.ai.chat.messages.UserMessage;
import org.springframework.ai.chat.model.ChatResponse;
import org.springframework.ai.chat.prompt.Prompt;
import org.springframework.ai.ollama.OllamaChatModel;
import org.springframework.ai.ollama.api.OllamaChatOptions;
import org.springframework.stereotype.Component;
import tools.jackson.core.type.TypeReference;
import tools.jackson.databind.ObjectMapper;

/**
 * Drives Ollama generation through Spring AI's {@link OllamaChatModel}, reproducing the Go pipeline's
 * robustness with Spring AI features rather than raw HTTP:
 *
 * <ul>
 *   <li>per-stage {@link OllamaChatOptions} (temperature/topP/repeatPenalty/numCtx/numPredict);</li>
 *   <li>structured output via {@code format} (a parsed JSON-schema map), with a {@code "json"} fallback;</li>
 *   <li>the {@code think} flag via {@code disableThinking()}/{@code enableThinking()} for qwen3;</li>
 *   <li>the 4-attempt fallback on HTTP 400: (schema, think off) → (schema, think on) →
 *       ("json", think off) → ("json", think on).</li>
 * </ul>
 */
@Component
public class OllamaGenerateClient {

    private static final Logger log = LoggerFactory.getLogger(OllamaGenerateClient.class);

    public enum Profile {
        /** Chapter body generation (qwen3: warmer, capped length). */
        NARRATIVE,
        /** Repairs/titles/closings (qwen3: cooler). */
        REPAIR,
        /** Non-qwen3 / default tuning. */
        DEFAULT
    }

    public record Outcome(String rawText, int attempt, String formatUsed, boolean thinkEnabled) {
    }

    private final OllamaChatModel chatModel;
    private final ObjectMapper mapper;

    public OllamaGenerateClient(OllamaChatModel chatModel, ObjectMapper mapper) {
        this.chatModel = chatModel;
        this.mapper = mapper;
    }

    /**
     * Generates with the schema-then-json / think-off-then-on fallback sequence.
     *
     * @param schemaJson a JSON-schema string (structured output), or null/blank for free-form.
     */
    public Outcome generate(String model, String systemPrompt, String userPrompt, String schemaJson, Profile profile) {
        boolean qwen3 = model != null && model.toLowerCase(Locale.ROOT).startsWith("qwen3");
        boolean useSchema = schemaJson != null && schemaJson.strip().startsWith("{");

        record Attempt(Object format, boolean thinkEnabled, String label) {
        }
        List<Attempt> attempts = new ArrayList<>();
        Object schema = useSchema ? parseSchema(schemaJson) : "json";
        attempts.add(new Attempt(schema, false, "schema/think-off"));
        if (qwen3) {
            attempts.add(new Attempt(schema, true, "schema/think-on"));
        }
        if (useSchema) {
            attempts.add(new Attempt("json", false, "json/think-off"));
            if (qwen3) {
                attempts.add(new Attempt("json", true, "json/think-on"));
            }
        }

        RuntimeException last = null;
        for (int i = 0; i < attempts.size(); i++) {
            Attempt a = attempts.get(i);
            try {
                OllamaChatOptions options = buildOptions(model, profile, qwen3, a.format(), a.thinkEnabled());
                Prompt prompt = new Prompt(List.of(new SystemMessage(systemPrompt), new UserMessage(userPrompt)), options);
                ChatResponse res = chatModel.call(prompt);
                String text = res != null && res.getResult() != null && res.getResult().getOutput() != null
                        ? res.getResult().getOutput().getText() : "";
                return new Outcome(text == null ? "" : text, i + 1, a.format() instanceof String ? "json" : "schema",
                        a.thinkEnabled());
            } catch (RuntimeException e) {
                last = e;
                if (isBadRequest(e) && i < attempts.size() - 1) {
                    log.info("Ollama attempt {} ({}) returned 400; falling back", i + 1, a.label());
                    continue;
                }
                throw new GenerationException("Ollama generation failed on attempt " + (i + 1) + " (" + a.label() + ")", e);
            }
        }
        throw new GenerationException("Ollama generation exhausted all fallback attempts", last);
    }

    /** Single free-form generation (no structured format), used for the setup model test. */
    public String plainGenerate(String model, String prompt) {
        boolean qwen3 = model != null && model.toLowerCase(Locale.ROOT).startsWith("qwen3");
        OllamaChatOptions.Builder b = OllamaChatOptions.builder().model(model)
                .temperature(0.4).topP(0.85).numCtx(2048).numPredict(120);
        if (qwen3) {
            b.disableThinking();
        }
        ChatResponse res = chatModel.call(new Prompt(List.of(new UserMessage(prompt)), b.build()));
        return res != null && res.getResult() != null && res.getResult().getOutput() != null
                ? res.getResult().getOutput().getText() : "";
    }

    /** Releases the model from memory (keep_alive=0) with a trivial request. Best-effort. */
    public void unload(String model) {
        try {
            OllamaChatOptions options = OllamaChatOptions.builder().model(model).keepAlive("0").numPredict(1).build();
            chatModel.call(new Prompt(List.of(new UserMessage("ok")), options));
        } catch (RuntimeException e) {
            log.debug("model unload best-effort failed: {}", e.getMessage());
        }
    }

    private OllamaChatOptions buildOptions(String model, Profile profile, boolean qwen3, Object format, boolean thinkEnabled) {
        OllamaChatOptions.Builder b = OllamaChatOptions.builder().model(model).format(format);
        // Per-stage tuning (mirrors Go option matrix).
        if (profile == Profile.NARRATIVE && qwen3) {
            b.temperature(0.52).topP(0.88).repeatPenalty(1.1).numCtx(8192).numPredict(1200);
        } else if (profile == Profile.REPAIR && qwen3) {
            b.temperature(0.35).topP(0.82).repeatPenalty(1.1).numCtx(8192);
        } else {
            b.temperature(0.5).topP(0.85).repeatPenalty(1.1).numCtx(8192);
        }
        if (qwen3) {
            if (thinkEnabled) {
                b.enableThinking();
            } else {
                b.disableThinking();
            }
        }
        return b.build();
    }

    private Object parseSchema(String schemaJson) {
        try {
            return mapper.readValue(schemaJson, new TypeReference<java.util.Map<String, Object>>() {
            });
        } catch (Exception e) {
            // Fall back to the literal "json" format if the schema can't be parsed.
            log.warn("schema parse failed, using plain json format: {}", e.getMessage());
            return "json";
        }
    }

    private static boolean isBadRequest(Throwable e) {
        Throwable t = e;
        while (t != null) {
            if (t instanceof org.springframework.web.client.HttpClientErrorException he
                    && he.getStatusCode().value() == 400) {
                return true;
            }
            String m = t.getMessage();
            if (m != null && (m.contains("400") || m.toLowerCase(Locale.ROOT).contains("bad request"))) {
                return true;
            }
            t = t.getCause();
        }
        return false;
    }
}
