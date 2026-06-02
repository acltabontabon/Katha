package com.katha.quality;

import com.katha.dto.ChapterCarryForwardDTO;
import com.katha.dto.ChapterMaterialDTO;
import com.katha.dto.ChapterNarrativeDTO;
import com.katha.generation.ChapterSchemas;
import com.katha.generation.ModelJsonExtractor;
import com.katha.generation.OllamaGenerateClient;
import java.util.List;
import java.util.Optional;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/**
 * Targeted per-field repair passes (title, closing line) via Spring AI, mirroring Go
 * {@code internal/quality/repair_title.go} and {@code repair.go}. Each is a single structured call
 * with the dedicated repair schema; failures leave the field unchanged so generation never breaks.
 */
@Component
public class ChapterRepair {

    private static final Logger log = LoggerFactory.getLogger(ChapterRepair.class);

    private static final String TITLE_REPAIR_SYSTEM =
            "You rewrite only the Katha chapter title. Output a single JSON object with key \"title\" (string). "
            + "No markdown, no fences, no other keys.\n"
            + "The title must read like a human journal chapter name: grounded, specific, not corporate, not a "
            + "comma-separated list of repositories or projects.\n"
            + "Do not list project names. Capture movement: what became clearer, less fragile, more connected, more "
            + "usable, or more real. Prefer concrete verbs and nouns.\n"
            + "Use the same full-send hostile dev-journal voice—nasty hooks, bleak comedy, petty indictment of the "
            + "WEEK—never a placid diary label nor a repo roll-call; never generic chaos cliché spine (\"the codebase\", "
            + "\"tiny fire\", \"goblin\", \"void\", \"chaos\", \"meanwhile\", \"somehow\").";

    private static final String CLOSING_REPAIR_SYSTEM =
            "You fix only the Katha field chapter.closingLine (\"Line to Keep\"). Match Katha's single voice: "
            + "full-send hostile dev journal—bleak, melodramatic, savage ABOUT the slipped work/repos/tools/process, "
            + "never sanitized corporate calm or LinkedIn fluff. Roast diffs/log reality with teeth; bleak self-own only "
            + "when tethered to material. Never: slurs, hate, sexual degradation, gratuitous punching at coworkers or "
            + "named third parties. Strong profanity is allowed when earned. It is one margin-note sentence that could "
            + "have come from the author after rereading the chapter—not a chapter summary, not a takeaway, not a "
            + "motivational quote.\n\n"
            + "Output a single JSON object with key \"closingLine\" (one string, or null). No markdown, no fences, no "
            + "other keys.\n\n"
            + "Rules for closingLine when non-null: exactly one sentence; 8–28 words (aim 10–24); first-person when "
            + "natural; not corporate; not fake-poetic; must name a concrete anchor from the supplied material or "
            + "chapter body; must read like a margin note; no fake-depth shells unless paired with a concrete hinge "
            + "(because, when, once, after, by, instead of, or not … but). Banned shapes: \"X stopped being Y and "
            + "started …\", \"X mattered because …\", \"The real work was not X — it was Y\", \"X only works when Y\", "
            + "\"path … could follow\", quiet promise, quiet shaping, felt real, journey, pieces connecting, foundation "
            + "laid, progress was made, tools began to take shape, the work was about.\n\n"
            + "Return only: {\"closingLine\": \"...\"} or {\"closingLine\": null}.";

    private final OllamaGenerateClient client;
    private final JsonMapper json = JsonMapper.builder()
            .disable(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES)
            .disable(DeserializationFeature.FAIL_ON_NULL_FOR_PRIMITIVES)
            .build();

    public ChapterRepair(OllamaGenerateClient client) {
        this.client = client;
    }

    /** Returns a rewritten title, or empty if the repair call failed (caller keeps the original). */
    public Optional<String> repairTitle(String model, ChapterNarrativeDTO ch, List<String> issues,
                                        String writingMode, String rangeLabel) {
        String body = truncate(String.join("\n\n", ch.body() == null ? List.of() : ch.body()), 4500);
        String user = "Rewrite only the title. Do not list project names. Capture the chapter's movement in 3–8 words. "
                + "Keep it grounded in the material. Return JSON: { \"title\": \"...\" }\n\n"
                + "writingMode: " + writingMode + "\nrangeLabel: " + rangeLabel + "\n"
                + "validationIssues: " + issues + "\ncurrentTitle: \"" + nz(ch.title()) + "\"\n"
                + "chapterBody (for grounding only; do not rewrite):\n" + body;
        try {
            var outcome = client.generate(model, TITLE_REPAIR_SYSTEM, user, ChapterSchemas.REPAIR_TITLE,
                    OllamaGenerateClient.Profile.NARRATIVE);
            JsonNode node = json.readTree(ModelJsonExtractor.extract(outcome.rawText()));
            String title = node.path("title").asString("").trim();
            return title.isEmpty() ? Optional.empty() : Optional.of(title);
        } catch (Exception e) {
            log.info("title repair failed, keeping original: {}", e.getMessage());
            return Optional.empty();
        }
    }

    /** Result of a closing-line repair: present=call succeeded, value may be null (drop the line). */
    public record ClosingResult(boolean ok, String closingLine) {
    }

    public ClosingResult repairClosing(String model, ChapterNarrativeDTO ch, List<String> issues,
                                       String writingMode, String rangeLabel, ChapterMaterialDTO material) {
        ChapterCarryForwardDTO cf = ch.carryForward();
        String cfOne = cf != null && cf.oneSentence() != null ? cf.oneSentence().trim() : "";
        String cfTake = cf != null && cf.takeaway() != null ? cf.takeaway().trim() : "";
        String body = truncate(String.join("\n\n", ch.body() == null ? List.of() : ch.body()), 8000);
        String matJson;
        try {
            matJson = truncate(json.writeValueAsString(material), 8000);
        } catch (Exception e) {
            matJson = "{}";
        }
        String user = "writingMode: " + writingMode + "\nrangeLabel: " + rangeLabel + "\n"
                + "chapterTitle: \"" + nz(ch.title()) + "\"\nopeningLine: \"" + nz(ch.openingLine()) + "\"\n"
                + "chapterBody (for grounding only): " + body + "\n"
                + "materialJSON (trimmed): " + matJson + "\n"
                + "carryForward.oneSentence (do not copy/near-paraphrase): \"" + cfOne + "\"\n"
                + "carryForward.takeaway (field_note; do not copy): \"" + cfTake + "\"\n"
                + "validationIssues: " + issues + "\n"
                + "currentClosingLine: \"" + nz(ch.closingLine()) + "\"\n\n"
                + "Return JSON only: {\"closingLine\": \"<one sentence, 8–28 words, or null>\"}";
        try {
            var outcome = client.generate(model, CLOSING_REPAIR_SYSTEM, user, ChapterSchemas.REPAIR_CLOSING,
                    OllamaGenerateClient.Profile.NARRATIVE);
            JsonNode node = json.readTree(ModelJsonExtractor.extract(outcome.rawText()));
            JsonNode cl = node.path("closingLine");
            if (cl.isNull() || cl.isMissingNode()) {
                return new ClosingResult(true, null);
            }
            String s = cl.asString("").trim();
            return new ClosingResult(true, s.isEmpty() ? null : s);
        } catch (Exception e) {
            log.info("closing repair failed, keeping original: {}", e.getMessage());
            return new ClosingResult(false, ch.closingLine());
        }
    }

    private static String nz(String s) {
        return s == null ? "" : s;
    }

    private static String truncate(String s, int max) {
        if (s == null) {
            return "";
        }
        return s.length() <= max ? s : s.substring(0, max) + "…";
    }
}
