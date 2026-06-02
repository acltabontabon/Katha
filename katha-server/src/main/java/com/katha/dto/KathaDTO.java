package com.katha.dto;

/** One chapter document for the UI (journal v2 schema). */
public record KathaDTO(
        String id,
        String createdAt,
        ChapterRangePayloadDTO range,
        ChapterSourceDTO source,
        ChapterNarrativeDTO chapter,
        ChapterMaterialDTO material,
        GenerationDTO generation,
        SourceMetadataDTO sourceMetadata) {
}
