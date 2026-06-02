package com.katha.dto;

import static org.assertj.core.api.Assertions.assertThat;

import com.fasterxml.jackson.annotation.JsonInclude;
import java.util.List;
import org.junit.jupiter.api.Test;
import tools.jackson.databind.ObjectMapper;
import tools.jackson.databind.json.JsonMapper;

/**
 * Locks the wire contract the React frontend (frontend/src/types.ts) depends on: camelCase property
 * names, NON_NULL omission of optional fields, and round-trip fidelity.
 */
class DtoJsonContractTest {

    private final ObjectMapper mapper = JsonMapper.builder()
            .changeDefaultPropertyInclusion(incl -> incl.withValueInclusion(JsonInclude.Include.NON_NULL))
            .build();

    @Test
    void chapterSummarySerializesExpectedKeys() throws Exception {
        var dto = new ChapterSummaryDTO("id1", "A Title", "weekly", "2026-05-24", "2026-05-31", "2026-05-31T10:00:00Z");
        String json = mapper.writeValueAsString(dto);
        assertThat(json).contains("\"rangeType\":\"weekly\"", "\"rangeStart\":", "\"createdAt\":");
    }

    @Test
    void optionalNullFieldsAreOmitted() throws Exception {
        var range = new ChapterRangePayloadDTO("2026-05-24T00:00:00Z", "2026-05-31T00:00:00Z", "May 24 – 31", null);
        String json = mapper.writeValueAsString(range);
        assertThat(json).doesNotContain("preset");
        assertThat(json).contains("\"label\":\"May 24 – 31\"");
    }

    @Test
    void kathaDtoRoundTrips() throws Exception {
        var dto = new KathaDTO(
                "chap-1",
                "2026-05-31T10:00:00Z",
                new ChapterRangePayloadDTO("2026-05-24T00:00:00Z", "2026-05-31T00:00:00Z", "May 24 – 31", "weekly"),
                new ChapterSourceDTO("github", 3, 5, 12),
                new ChapterNarrativeDTO(1, "Title", "Opening.", List.of("p1", "p2"), "Close.", List.of("tag"),
                        new ChapterCarryForwardDTO(2, null, null, null, null, null, List.of("repo"),
                                null, null, null, null, null, null)),
                new ChapterMaterialDTO(List.of(new MaterialFragmentDTO("owner/repo", "repo", List.of("a", "b"))),
                        new MaterialThreadDTO("Activity trace", "summary")),
                new GenerationDTO("ollama", "qwen3:8b", "professional", null),
                new SourceMetadataDTO("github", "github.com", null));

        String json = mapper.writeValueAsString(dto);
        KathaDTO back = mapper.readValue(json, KathaDTO.class);
        assertThat(back).isEqualTo(dto);
        // closingLine present (non-null), carryForward.version present, scope omitted.
        assertThat(json).contains("\"closingLine\":\"Close.\"", "\"version\":2");
        assertThat(json).doesNotContain("\"scope\"");
    }
}
