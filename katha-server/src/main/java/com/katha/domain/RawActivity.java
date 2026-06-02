package com.katha.domain;

import java.time.Instant;
import java.util.List;
import java.util.Map;

/**
 * One raw activity signal from a source provider (commit, PR, issue, event), before normalization
 * into chapter material. Mirrors Go {@code domain.RawActivity}.
 */
public record RawActivity(
        String id,
        String source,
        String type,
        String title,
        String description,
        String repo,
        String url,
        Instant timestamp,
        Map<String, Object> metadata,
        List<String> tags) {
}
