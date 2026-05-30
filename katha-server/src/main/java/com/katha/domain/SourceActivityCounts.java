package com.katha.domain;

/** GitHub/GitLab fetch summary persisted with a chapter (non-secret). */
public record SourceActivityCounts(int activity, int commits, int prs, int issues, int repos) {

    public static SourceActivityCounts empty() {
        return new SourceActivityCounts(0, 0, 0, 0, 0);
    }
}
