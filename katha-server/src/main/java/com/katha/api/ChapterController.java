package com.katha.api;

import com.katha.app.ChapterService;
import com.katha.dto.ChapterSummaryDTO;
import com.katha.dto.KathaDTO;
import java.util.List;
import java.util.Map;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

/** Saved-chapter endpoints (RecentChapters / GetChapter / DeleteChapter / DeleteAllChapters / app info). */
@RestController
@RequestMapping("/api")
public class ChapterController {

    private final ChapterService chapters;

    public ChapterController(ChapterService chapters) {
        this.chapters = chapters;
    }

    @GetMapping("/chapters")
    public List<ChapterSummaryDTO> recentChapters(@RequestParam(defaultValue = "10") int limit) {
        return chapters.recentChapters(limit);
    }

    @GetMapping("/chapters/{id}")
    public ResponseEntity<KathaDTO> getChapter(@PathVariable String id) {
        return chapters.getChapter(id).map(ResponseEntity::ok).orElseGet(() -> ResponseEntity.notFound().build());
    }

    @DeleteMapping("/chapters/{id}")
    public ResponseEntity<Void> deleteChapter(@PathVariable String id) {
        chapters.deleteChapter(id);
        return ResponseEntity.noContent().build();
    }

    @DeleteMapping("/chapters")
    public ResponseEntity<Void> deleteAllChapters() {
        chapters.deleteAllChapters();
        return ResponseEntity.noContent().build();
    }

    @GetMapping("/app/version")
    public Map<String, String> appVersion() {
        return Map.of("version", chapters.appVersion());
    }

    @GetMapping("/app/local-data-path")
    public Map<String, String> localDataPath() {
        return Map.of("path", chapters.localDataPath());
    }
}
