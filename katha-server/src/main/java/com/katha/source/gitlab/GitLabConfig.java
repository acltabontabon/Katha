package com.katha.source.gitlab;

import java.util.List;

/**
 * GitLab discovery + import options. {@code scope} is {@code user|group|projects}. Commit ownership
 * is matched against the authenticated user's emails plus {@code commitEmailAliases}.
 */
public record GitLabConfig(
        String baseUrl,
        String token,
        String scope,
        String groupPath,
        List<String> projectPaths,
        boolean includeArchived,
        boolean includeMergeRequests,
        boolean includeIssues,
        List<String> commitEmailAliases) {

    public static final String SCOPE_USER = "user";
    public static final String SCOPE_GROUP = "group";
    public static final String SCOPE_PROJECTS = "projects";
}
