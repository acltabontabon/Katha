package com.katha.domain;

import com.katha.dto.ChapterMaterialDTO;
import com.katha.dto.ChapterNarrativeDTO;
import com.katha.dto.ChapterSourceDTO;
import com.katha.dto.GenerationDTO;
import com.katha.dto.SourceMetadataDTO;
import java.time.Instant;

/**
 * One generated chapter: the normalized narrative plus the material/diagnostics that produced it.
 *
 * <p>This is the single in-memory aggregate the pipeline produces, the repository persists, and the
 * API mapper turns into a {@code KathaDTO}. It composes the DTO sub-records directly (the original Go
 * code kept a parallel {@code domain.*} / {@code *DTO} split; this rebuild collapses them).
 */
public record Katha(
        String id,
        Instant createdAt,
        TimeRange range,
        ChapterSourceDTO source,
        ChapterNarrativeDTO chapter,
        ChapterMaterialDTO material,
        GenerationDTO generation,
        SourceMetadataDTO sourceMetadata) {
}
