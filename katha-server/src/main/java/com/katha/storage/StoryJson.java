package com.katha.storage;

import com.katha.dto.ChapterMaterialDTO;
import com.katha.dto.ChapterNarrativeDTO;
import com.katha.dto.ChapterSourceDTO;
import com.katha.dto.GenerationDTO;

/**
 * Canonical shape stored in the {@code chapters.story_json} column (schema v3). The range here holds
 * only the display fields ({@code start}/{@code end}/{@code label}); the preset lives in the
 * {@code range_type} column, and provenance ({@code sourceMetadata}) lives in dedicated columns.
 */
public record StoryJson(
        int schemaVersion,
        RangeBlock range,
        ChapterSourceDTO source,
        ChapterNarrativeDTO chapter,
        ChapterMaterialDTO material,
        GenerationDTO generation) {

    public static final int CURRENT_SCHEMA_VERSION = 3;

    public record RangeBlock(String start, String end, String label) {
    }
}
