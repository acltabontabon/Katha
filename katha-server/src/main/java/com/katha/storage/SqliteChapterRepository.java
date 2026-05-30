package com.katha.storage;

import com.katha.domain.Katha;
import com.katha.domain.RangeFormatting;
import com.katha.domain.SourceActivityCounts;
import com.katha.domain.TimeRange;
import com.katha.dto.ChapterSummaryDTO;
import com.katha.dto.SourceMetadataDTO;
import java.time.Instant;
import java.time.format.DateTimeParseException;
import java.util.List;
import java.util.Optional;
import java.util.UUID;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Repository;
import tools.jackson.databind.ObjectMapper;

/** SQLite-backed {@link ChapterRepository} using plain {@link JdbcTemplate} (no JPA). */
@Repository
public class SqliteChapterRepository implements ChapterRepository {

    private final JdbcTemplate jdbc;
    private final ObjectMapper mapper;
    private final String databasePath;

    public SqliteChapterRepository(JdbcTemplate jdbc, ObjectMapper mapper,
                                   @org.springframework.beans.factory.annotation.Qualifier("kathaDatabasePath") String databasePath) {
        this.jdbc = jdbc;
        this.mapper = mapper;
        this.databasePath = databasePath;
    }

    @Override
    public String save(Katha katha, SourceActivityCounts counts) {
        if (katha.range() == null || katha.range().from() == null || katha.range().to() == null) {
            throw new IllegalArgumentException("sqlite: chapter range start/end must be set");
        }
        String id = (katha.id() == null || katha.id().isBlank()) ? UUID.randomUUID().toString() : katha.id();
        Instant created = katha.createdAt() != null ? katha.createdAt() : Instant.now();

        RangeFormatting.Presentation pres = RangeFormatting.present(katha.range());
        var story = new StoryJson(
                StoryJson.CURRENT_SCHEMA_VERSION,
                new StoryJson.RangeBlock(pres.start(), pres.end(), pres.label()),
                katha.source(),
                katha.chapter(),
                katha.material(),
                katha.generation());
        String storyJson = mapper.writeValueAsString(story);

        SourceMetadataDTO meta = katha.sourceMetadata();
        var gen = katha.generation();
        long durationMs = gen != null && gen.diagnostics() != null ? gen.diagnostics().durationMs() : 0L;
        String endpoint = gen != null && gen.diagnostics() != null ? gen.diagnostics().endpoint() : null;

        jdbc.update("""
                INSERT INTO chapters (
                  id, range_type, range_start, range_end, title,
                  story_json,
                  model_provider, model_name, model_endpoint, generation_duration_ms,
                  source_activity_count, source_commit_count, source_pr_count, source_issue_count, source_repo_count,
                  source_provider, source_host, source_scope,
                  created_at, updated_at
                ) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)""",
                id,
                katha.range().preset(),
                RangeFormatting.rfc3339(katha.range().from()),
                RangeFormatting.rfc3339(katha.range().to()),
                katha.chapter() != null ? katha.chapter().title() : "",
                storyJson,
                gen != null ? gen.provider() : null,
                gen != null ? gen.modelName() : null,
                endpoint,
                durationMs,
                counts.activity(), counts.commits(), counts.prs(), counts.issues(), counts.repos(),
                nullOrTrim(meta != null ? meta.provider() : null),
                nullOrTrim(meta != null ? meta.host() : null),
                nullOrTrim(meta != null ? meta.scope() : null),
                Instant.now().toString(),
                Instant.now().toString());
        return id;
    }

    @Override
    public Optional<Katha> get(String id) {
        List<Katha> found = jdbc.query("""
                SELECT id, range_type, range_start, range_end,
                       story_json, source_provider, source_host, source_scope, created_at
                  FROM chapters WHERE id = ?""",
                (rs, rowNum) -> {
                    StoryJson story = mapper.readValue(rs.getString("story_json"), StoryJson.class);
                    if (story.schemaVersion() != StoryJson.CURRENT_SCHEMA_VERSION) {
                        throw new IllegalStateException("story_json: unsupported schemaVersion " + story.schemaVersion());
                    }
                    TimeRange range = new TimeRange(
                            rs.getString("range_type"),
                            parseFlexible(rs.getString("range_start")),
                            parseFlexible(rs.getString("range_end")));
                    SourceMetadataDTO meta = new SourceMetadataDTO(
                            trim(rs.getString("source_provider")),
                            trim(rs.getString("source_host")),
                            blankToNull(rs.getString("source_scope")));
                    return new Katha(
                            rs.getString("id"),
                            parseFlexible(rs.getString("created_at")),
                            range,
                            story.source(),
                            story.chapter(),
                            story.material(),
                            story.generation(),
                            meta);
                }, id);
        return found.stream().findFirst();
    }

    @Override
    public List<ChapterSummaryDTO> listRecent(int limit) {
        int lim = limit <= 0 ? 10 : limit;
        return jdbc.query("""
                SELECT id, title, range_start, range_end, range_type, created_at
                  FROM chapters ORDER BY created_at DESC LIMIT ?""",
                (rs, rowNum) -> new ChapterSummaryDTO(
                        rs.getString("id"),
                        rs.getString("title"),
                        rs.getString("range_type"),
                        rs.getString("range_start"),
                        rs.getString("range_end"),
                        rs.getString("created_at")),
                lim);
    }

    @Override
    public void delete(String id) {
        jdbc.update("DELETE FROM chapters WHERE id = ?", id);
    }

    @Override
    public void deleteAll() {
        jdbc.update("DELETE FROM chapters");
    }

    @Override
    public boolean hasAnyChapters() {
        Integer n = jdbc.queryForObject("SELECT COUNT(*) FROM chapters", Integer.class);
        return n != null && n > 0;
    }

    @Override
    public String databasePath() {
        return databasePath;
    }

    private static Instant parseFlexible(String s) {
        if (s == null || s.isBlank()) {
            return null;
        }
        try {
            return Instant.parse(s);
        } catch (DateTimeParseException e) {
            // Tolerate offset forms like "2026-05-31T00:00:00+00:00".
            return java.time.OffsetDateTime.parse(s).toInstant();
        }
    }

    private static Object nullOrTrim(String s) {
        if (s == null || s.isBlank()) {
            return null;
        }
        return s.trim();
    }

    private static String trim(String s) {
        return s == null ? "" : s.trim();
    }

    private static String blankToNull(String s) {
        if (s == null || s.isBlank()) {
            return null;
        }
        return s.trim();
    }
}
