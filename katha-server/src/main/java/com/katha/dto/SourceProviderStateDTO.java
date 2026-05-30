package com.katha.dto;

import java.util.List;

public record SourceProviderStateDTO(
        String active,
        List<String> configured,
        boolean githubConnected,
        boolean gitlabConnected,
        String gitlabHost,
        String gitlabScope,
        String gitlabGroupPath,
        List<String> gitlabProjectPaths,
        boolean gitlabSkipMergeRequests,
        boolean gitlabSkipIssues,
        boolean gitlabIncludeArchived,
        String gitlabCommitEmailAliases) {
}
