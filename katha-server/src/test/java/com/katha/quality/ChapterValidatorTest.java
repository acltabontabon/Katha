package com.katha.quality;

import static org.assertj.core.api.Assertions.assertThat;

import com.katha.dto.ChapterMaterialDTO;
import com.katha.dto.ChapterNarrativeDTO;
import com.katha.dto.MaterialFragmentDTO;
import com.katha.dto.MaterialThreadDTO;
import java.util.List;
import org.junit.jupiter.api.Test;

class ChapterValidatorTest {

    private final ChapterValidator validator = new ChapterValidator();

    private static ChapterMaterialDTO material() {
        return new ChapterMaterialDTO(
                List.of(new MaterialFragmentDTO("acme/katha-app", "katha-app",
                        List.of("null token handling", "timezone drift"))),
                new MaterialThreadDTO("Activity trace", "bug fixing around tokens"));
    }

    private static ChapterNarrativeDTO chapter(String title, String closing) {
        return new ChapterNarrativeDTO(1, title, "I opened the katha-app logs and despaired.",
                List.of("Para about katha-app and null token handling.", "More about timezone drift."),
                closing, List.of("null-token", "timezone"), null);
    }

    @Test
    void flagsRepoListCatalogTitle() {
        var issues = validator.validate(chapter("Katha, Pragmata, and Loan", "x"), material(), "chapter");
        assertThat(issues.title()).anyMatch(s -> s.contains("catalog pattern"));
    }

    @Test
    void flagsCorporateTitleVocabulary() {
        var issues = validator.validate(chapter("Tooling Improvements", "x"), material(), "chapter");
        assertThat(issues.title()).anyMatch(s -> s.contains("corporate or abstract"));
    }

    @Test
    void acceptsAGroundedMovementTitle() {
        var issues = validator.validate(chapter("Null Tokens Got Less Fragile", null), material(), "chapter");
        assertThat(issues.title()).isEmpty();
    }

    @Test
    void flagsTooShortClosingLine() {
        var issues = validator.validate(chapter("Null Tokens Got Less Fragile", "Too short."), material(), "chapter");
        assertThat(issues.closingLine()).anyMatch(s -> s.contains("below min word count"));
    }

    @Test
    void flagsBannedStockClosingPhrasing() {
        var issues = validator.validate(
                chapter("Null Tokens Got Less Fragile", "It was a quiet promise that the journey had only begun here."),
                material(), "chapter");
        assertThat(issues.closingLine()).anyMatch(s -> s.contains("banned stock") || s.contains("journey")
                || s.contains("stock phrasing"));
    }

    @Test
    void acceptsGroundedClosingLineWithHinge() {
        var issues = validator.validate(
                chapter("Null Tokens Got Less Fragile",
                        "I finally trust the katha-app token path because the null token handling stopped guessing."),
                material(), "chapter");
        assertThat(issues.closingLine()).isEmpty();
    }
}
