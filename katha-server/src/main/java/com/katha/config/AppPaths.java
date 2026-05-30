package com.katha.config;

import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import org.springframework.stereotype.Component;

/**
 * Resolves Katha's application-data directory, matching the original Go layout so an existing
 * install's {@code katha.db} and {@code settings.json} remain compatible.
 *
 * <p>Mirrors Go's {@code appdata.ResolveAppDataPath}: uses the OS user-config dir + "Katha"
 * (macOS: {@code ~/Library/Application Support/Katha}), falling back to {@code ~/.local/share/katha}.
 */
@Component
public class AppPaths {

    private final Path root;

    public AppPaths() {
        this.root = resolveRoot();
    }

    private AppPaths(Path root) {
        this.root = root;
    }

    /** Test/embedding hook: pin the app-data root to an explicit directory. */
    public static AppPaths forRoot(Path root) {
        return new AppPaths(root);
    }

    /** Full path to {@code filename} inside the Katha app-data dir; parent dir is created if missing. */
    public Path resolve(String filename) {
        try {
            Files.createDirectories(root);
        } catch (Exception e) {
            throw new IllegalStateException("appdata: mkdir " + root + ": " + e.getMessage(), e);
        }
        return root.resolve(filename);
    }

    public Path root() {
        return root;
    }

    private static Path resolveRoot() {
        String os = System.getProperty("os.name", "").toLowerCase();
        String home = System.getProperty("user.home", "");
        if (os.contains("mac")) {
            return Paths.get(home, "Library", "Application Support", "Katha");
        }
        // Linux/other: honour XDG_CONFIG_HOME like Go's os.UserConfigDir, else ~/.config/Katha.
        String xdg = System.getenv("XDG_CONFIG_HOME");
        if (xdg != null && !xdg.isBlank()) {
            return Paths.get(xdg, "Katha");
        }
        if (!home.isBlank()) {
            return Paths.get(home, ".config", "Katha");
        }
        return Paths.get(".local", "share", "katha");
    }
}
