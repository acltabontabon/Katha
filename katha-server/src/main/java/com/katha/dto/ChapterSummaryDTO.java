package com.katha.dto;

/** Lightweight row for the recent-chapters list. */
public record ChapterSummaryDTO(
        String id,
        String title,
        String rangeType,
        String rangeStart,
        String rangeEnd,
        String createdAt) {
}
