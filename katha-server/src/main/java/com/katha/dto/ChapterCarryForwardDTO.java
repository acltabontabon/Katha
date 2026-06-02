package com.katha.dto;

import java.util.List;

/** Post-chapter work memory (v2) or legacy v1 fields when {@code version} is not 2. */
public record ChapterCarryForwardDTO(
        Integer version,
        String summary,
        List<String> talkingPoints,
        List<ChapterEvidenceGroupDTO> evidence,
        String takeaway,
        String nextThread,
        List<String> keepGoingWith,
        String whatMovedForward,
        String whyItMattered,
        String whatToContinue,
        String oneSentence,
        List<String> whatMovedForwardLines,
        String whatThisSays) {
}
