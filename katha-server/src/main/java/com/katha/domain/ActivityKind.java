package com.katha.domain;

/** Activity kinds (mirrors Go {@code domain.ActivityKind} string values). */
public final class ActivityKind {
    public static final String COMMIT = "commit";
    public static final String PULL_REQUEST = "pull_request";
    public static final String ISSUE = "issue";
    public static final String BUG_FIX = "bug_fix";
    public static final String REFACTOR = "refactor";
    public static final String FEATURE = "feature";

    private ActivityKind() {
    }
}
