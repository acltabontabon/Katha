package com.katha.dto;

import java.util.List;

public record ChapterNarrativeDTO(
        int number,
        String title,
        String openingLine,
        List<String> body,
        String closingLine,
        List<String> tags,
        ChapterCarryForwardDTO carryForward) {
}
