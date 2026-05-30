package com.katha.api;

import com.katha.app.SourceService;
import com.katha.dto.GitHubVerificationDTO;
import com.katha.dto.GitLabVerificationDTO;
import com.katha.dto.SourceProviderStateDTO;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/** Source-provider endpoints (verify/remove tokens, active provider, provider state). */
@RestController
@RequestMapping("/api/source")
public class SourceController {

    private final SourceService sources;

    public SourceController(SourceService sources) {
        this.sources = sources;
    }

    public record GitHubVerifyRequest(String token) {
    }

    public record GitLabVerifyRequest(String host, String token, String scope, String groupPath,
                                      String projectPathsCsv, boolean includeArchived, boolean includeMrs,
                                      boolean includeIssues, String commitEmailAliases) {
    }

    public record ActiveProviderRequest(String provider) {
    }

    @PostMapping("/github/verify")
    public GitHubVerificationDTO verifyGitHub(@RequestBody GitHubVerifyRequest req) {
        return sources.verifyGitHubToken(req.token());
    }

    @PostMapping("/github/remove")
    public ResponseEntity<Void> removeGitHub() {
        sources.removeGitHubToken();
        return ResponseEntity.noContent().build();
    }

    @PostMapping("/gitlab/verify")
    public GitLabVerificationDTO verifyGitLab(@RequestBody GitLabVerifyRequest req) {
        return sources.verifyGitLabToken(req.host(), req.token(), req.scope(), req.groupPath(), req.projectPathsCsv(),
                req.includeArchived(), req.includeMrs(), req.includeIssues(), req.commitEmailAliases());
    }

    @PostMapping("/gitlab/remove")
    public ResponseEntity<Void> removeGitLab() {
        sources.removeGitLabToken();
        return ResponseEntity.noContent().build();
    }

    @PostMapping("/active")
    public ResponseEntity<Void> setActive(@RequestBody ActiveProviderRequest req) {
        sources.setActiveSourceProvider(req.provider());
        return ResponseEntity.noContent().build();
    }

    @GetMapping("/state")
    public SourceProviderStateDTO state() {
        return sources.getSourceProviderState();
    }
}
