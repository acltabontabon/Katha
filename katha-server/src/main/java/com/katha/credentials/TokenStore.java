package com.katha.credentials;

import com.katha.config.AppPaths;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.attribute.PosixFilePermission;
import java.util.EnumSet;
import java.util.Optional;
import java.util.Set;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.stereotype.Component;

/**
 * Persists GitHub/GitLab PATs outside SQLite — macOS Keychain via the {@code security} CLI, with a
 * restricted (0600) file fallback. Mirrors Go {@code credentials.TokenStore}: keychain service
 * "Katha", accounts {@code github_pat} (legacy) / {@code katha_<provider>_pat}.
 */
@Component
public class TokenStore {

    private static final Logger log = LoggerFactory.getLogger(TokenStore.class);
    private static final String KEYCHAIN_SERVICE = "Katha";
    private static final String KEYCHAIN_ACCOUNT_GITHUB = "github_pat";

    private final AppPaths paths;
    private final boolean macos = System.getProperty("os.name", "").toLowerCase().contains("mac");

    public TokenStore(AppPaths paths) {
        this.paths = paths;
    }

    public void saveGitHubToken(String token) {
        saveSourceToken("github", token);
    }

    public Optional<String> getGitHubToken() {
        return getSourceToken("github");
    }

    public void deleteGitHubToken() {
        deleteSourceToken("github");
    }

    public void saveSourceToken(String provider, String token) {
        String p = normalize(provider);
        if (p.isEmpty()) {
            throw new IllegalArgumentException("empty provider");
        }
        String trimmed = token == null ? "" : token.trim();
        if (trimmed.isEmpty()) {
            throw new IllegalArgumentException("empty token");
        }
        if (macos && saveToKeychain(account(p), trimmed)) {
            return;
        }
        saveFallbackFile(p, trimmed);
    }

    public Optional<String> getSourceToken(String provider) {
        String p = normalize(provider);
        if (p.isEmpty()) {
            return Optional.empty();
        }
        if (macos) {
            String fromKeychain = getFromKeychain(account(p));
            if (fromKeychain != null && !fromKeychain.isEmpty()) {
                return Optional.of(fromKeychain);
            }
        }
        Path file = fallbackPath(p);
        if (Files.exists(file)) {
            try {
                return Optional.of(Files.readString(file).trim());
            } catch (IOException e) {
                log.warn("token: read fallback {} failed: {}", file, e.getMessage());
            }
        }
        return Optional.empty();
    }

    public void deleteSourceToken(String provider) {
        String p = normalize(provider);
        if (macos) {
            deleteFromKeychain(account(p));
        }
        try {
            Files.deleteIfExists(fallbackPath(p));
        } catch (IOException e) {
            log.warn("token: delete fallback failed: {}", e.getMessage());
        }
    }

    private static String normalize(String provider) {
        return provider == null ? "" : provider.trim().toLowerCase();
    }

    private static String account(String provider) {
        return provider.equals("github") ? KEYCHAIN_ACCOUNT_GITHUB : "katha_" + provider + "_pat";
    }

    private Path fallbackPath(String provider) {
        String p = provider.isEmpty() ? "unknown" : provider;
        return paths.root().resolve(p + ".token");
    }

    private void saveFallbackFile(String provider, String token) {
        try {
            Path file = fallbackPath(provider);
            Files.createDirectories(file.getParent());
            Files.writeString(file, token);
            trySetOwnerOnly(file);
        } catch (IOException e) {
            throw new IllegalStateException("token: write fallback: " + e.getMessage(), e);
        }
    }

    private static void trySetOwnerOnly(Path file) {
        try {
            Set<PosixFilePermission> perms = EnumSet.of(PosixFilePermission.OWNER_READ, PosixFilePermission.OWNER_WRITE);
            Files.setPosixFilePermissions(file, perms);
        } catch (UnsupportedOperationException | IOException ignored) {
            // Non-POSIX filesystem; best effort.
        }
    }

    private boolean saveToKeychain(String account, String token) {
        // Delete any existing entry first (mirrors Go), then add with -U (update if present).
        run("security", "delete-generic-password", "-s", KEYCHAIN_SERVICE, "-a", account);
        return run("security", "add-generic-password", "-U", "-s", KEYCHAIN_SERVICE, "-a", account, "-w", token) == 0;
    }

    private String getFromKeychain(String account) {
        try {
            Process proc = new ProcessBuilder(
                    "security", "find-generic-password", "-s", KEYCHAIN_SERVICE, "-a", account, "-w")
                    .redirectErrorStream(false)
                    .start();
            String out = new String(proc.getInputStream().readAllBytes());
            int code = proc.waitFor();
            return code == 0 ? out.trim() : null;
        } catch (IOException | InterruptedException e) {
            if (e instanceof InterruptedException) {
                Thread.currentThread().interrupt();
            }
            return null;
        }
    }

    private void deleteFromKeychain(String account) {
        run("security", "delete-generic-password", "-s", KEYCHAIN_SERVICE, "-a", account);
    }

    private int run(String... cmd) {
        try {
            Process proc = new ProcessBuilder(cmd).redirectOutput(ProcessBuilder.Redirect.DISCARD)
                    .redirectError(ProcessBuilder.Redirect.DISCARD).start();
            return proc.waitFor();
        } catch (IOException e) {
            return -1;
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            return -1;
        }
    }
}
