package com.katha.store;

import static org.assertj.core.api.Assertions.assertThat;

import com.katha.config.AppPaths;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

class FileSettingsStoreTest {

    @Test
    void loadReturnsDefaultsWhenMissing(@TempDir Path tmp) {
        var store = new FileSettingsStore(AppPaths.forRoot(tmp));
        AppSettings s = store.load();
        assertThat(s.setupCompleted).isFalse();
        assertThat(s.selectedDefaultRange).isEmpty();
        assertThat(s.gitlabProjectPaths).isEmpty();
    }

    @Test
    void saveThenLoadRoundTrips(@TempDir Path tmp) throws Exception {
        var store = new FileSettingsStore(AppPaths.forRoot(tmp));
        AppSettings s = new AppSettings();
        s.setupCompleted = true;
        s.localAIReady = true;
        s.modelName = "qwen3:8b";
        s.selectedDefaultRange = "weekly";
        s.githubConnected = true;
        s.githubUsername = "octocat";
        s.activeSourceProvider = "github";
        s.gitlabProjectPaths = List.of("group/proj-a", "group/proj-b");
        s.window.width = 1280;
        s.window.height = 920;
        store.save(s);

        // File is human-readable JSON with expected camelCase keys.
        String json = Files.readString(tmp.resolve("settings.json"));
        assertThat(json).contains("\"setupCompleted\" : true", "\"modelName\" : \"qwen3:8b\"", "\"window\"");

        AppSettings back = store.load();
        assertThat(back.setupCompleted).isTrue();
        assertThat(back.modelName).isEqualTo("qwen3:8b");
        assertThat(back.githubUsername).isEqualTo("octocat");
        assertThat(back.gitlabProjectPaths).containsExactly("group/proj-a", "group/proj-b");
        assertThat(back.window.width).isEqualTo(1280);
    }
}
