package com.katha.storage;

import static org.assertj.core.api.Assertions.assertThat;

import com.fasterxml.jackson.annotation.JsonInclude;
import com.katha.domain.Katha;
import com.katha.domain.SourceActivityCounts;
import com.katha.domain.TimeRange;
import com.katha.dto.ChapterMaterialDTO;
import com.katha.dto.ChapterNarrativeDTO;
import com.katha.dto.ChapterSourceDTO;
import com.katha.dto.GenerationDTO;
import com.katha.dto.MaterialFragmentDTO;
import com.katha.dto.MaterialThreadDTO;
import com.katha.dto.SourceMetadataDTO;
import java.nio.file.Path;
import java.time.Instant;
import java.util.List;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;
import org.sqlite.SQLiteConfig;
import org.sqlite.SQLiteDataSource;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.jdbc.datasource.DataSourceTransactionManager;
import org.springframework.transaction.support.TransactionTemplate;
import tools.jackson.databind.ObjectMapper;
import tools.jackson.databind.json.JsonMapper;

class SqliteChapterRepositoryTest {

    private SqliteChapterRepository repo;

    @BeforeEach
    void setUp(@TempDir Path tmp) {
        String dbPath = tmp.resolve("katha.db").toAbsolutePath().toString();
        SQLiteConfig cfg = new SQLiteConfig();
        cfg.setJournalMode(SQLiteConfig.JournalMode.WAL);
        cfg.enforceForeignKeys(true);
        cfg.setBusyTimeout(5000);
        SQLiteDataSource ds = new SQLiteDataSource(cfg);
        ds.setUrl("jdbc:sqlite:" + dbPath);

        JdbcTemplate jdbc = new JdbcTemplate(ds);
        TransactionTemplate tx = new TransactionTemplate(new DataSourceTransactionManager(ds));
        new MigrationRunner(jdbc, tx).run();

        ObjectMapper mapper = JsonMapper.builder()
                .changeDefaultPropertyInclusion(incl -> incl.withValueInclusion(JsonInclude.Include.NON_NULL))
                .build();
        repo = new SqliteChapterRepository(jdbc, mapper, dbPath);
    }

    @Test
    void migrationsLeaveV3Schema() {
        assertThat(repo.hasAnyChapters()).isFalse();
    }

    @Test
    void saveListGetDeleteRoundTrip() {
        Katha katha = sampleChapter();
        String id = repo.save(katha, new SourceActivityCounts(42, 30, 5, 7, 3));
        assertThat(id).isNotBlank();
        assertThat(repo.hasAnyChapters()).isTrue();

        List<?> recent = repo.listRecent(10);
        assertThat(recent).hasSize(1);

        Katha loaded = repo.get(id).orElseThrow();
        assertThat(loaded.id()).isEqualTo(id);
        assertThat(loaded.range().preset()).isEqualTo("weekly");
        assertThat(loaded.chapter().title()).isEqualTo("The Title");
        assertThat(loaded.chapter().body()).containsExactly("para one", "para two");
        assertThat(loaded.material().fragments()).hasSize(1);
        assertThat(loaded.generation().modelName()).isEqualTo("qwen3:8b");
        assertThat(loaded.sourceMetadata().provider()).isEqualTo("github");

        repo.delete(id);
        assertThat(repo.get(id)).isEmpty();
        assertThat(repo.hasAnyChapters()).isFalse();
    }

    private static Katha sampleChapter() {
        return new Katha(
                null,
                Instant.parse("2026-05-31T10:00:00Z"),
                new TimeRange("weekly", Instant.parse("2026-05-24T00:00:00Z"), Instant.parse("2026-05-31T00:00:00Z")),
                new ChapterSourceDTO("github", 3, 5, 12),
                new ChapterNarrativeDTO(1, "The Title", "Opening.", List.of("para one", "para two"),
                        "Closing.", List.of("tag-a", "tag-b"), null),
                new ChapterMaterialDTO(
                        List.of(new MaterialFragmentDTO("owner/repo", "repo", List.of("did a thing", "did another"))),
                        new MaterialThreadDTO("Activity trace", "summary")),
                new GenerationDTO("ollama", "qwen3:8b", "reflective", null),
                new SourceMetadataDTO("github", "github.com", null));
    }
}
