package com.katha.dto;

public record ChapterSourceDTO(
        String provider,
        int mainSources,
        int smallerTouches,
        int scannedSources) {
}
