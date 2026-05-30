package com.katha.app;

import com.katha.config.OllamaConfig;
import com.katha.dto.StartupContextDTO;
import com.katha.storage.ChapterRepository;
import com.katha.store.AppSettings;
import com.katha.store.FileSettingsStore;
import org.springframework.stereotype.Service;

/** Fast snapshot the UI reads on launch (no network calls). */
@Service
public class StartupService {

    private final FileSettingsStore settingsStore;
    private final ChapterRepository repository;
    private final OllamaConfig config;

    public StartupService(FileSettingsStore settingsStore, ChapterRepository repository, OllamaConfig config) {
        this.settingsStore = settingsStore;
        this.repository = repository;
        this.config = config;
    }

    public StartupContextDTO getStartupContext() {
        AppSettings s = settingsStore.load();
        String model = s.modelName != null && !s.modelName.isBlank() ? s.modelName : config.defaultModel();
        return new StartupContextDTO(
                s.setupCompleted,
                s.githubConnected,
                s.gitlabConnected,
                emptyToNull(s.activeSourceProvider),
                nz(s.githubUsername),
                nz(s.githubAvatarUrl),
                emptyToNull(s.gitlabUsername),
                emptyToNull(s.gitlabAvatarUrl),
                emptyToNull(s.gitlabHost),
                nz(s.selectedDefaultRange),
                model,
                config.baseUrl(),
                s.localAIReady,
                nz(s.lastLocalAIReadyAt),
                repository.hasAnyChapters());
    }

    private static String nz(String s) {
        return s == null ? "" : s;
    }

    private static String emptyToNull(String s) {
        return s == null || s.isBlank() ? null : s;
    }
}
