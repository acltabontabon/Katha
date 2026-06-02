package com.katha.store;

import com.fasterxml.jackson.annotation.JsonInclude;
import com.katha.config.AppPaths;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import org.springframework.stereotype.Component;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.ObjectMapper;
import tools.jackson.databind.json.JsonMapper;

/**
 * Loads/saves {@link AppSettings} as pretty-printed JSON at {@code <appdata>/settings.json}.
 * Returns defaults when the file is absent. Uses its own field-visible mapper so settings
 * (de)serialization is decoupled from the API's NON_NULL mapper. Thread-safe via a monitor.
 */
@Component
public class FileSettingsStore {

    private final Path path;
    private final Object lock = new Object();
    private final ObjectMapper mapper = JsonMapper.builder()
            .changeDefaultPropertyInclusion(incl -> incl.withValueInclusion(JsonInclude.Include.ALWAYS))
            .disable(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES)
            .build();

    public FileSettingsStore(AppPaths paths) {
        this.path = paths.resolve("settings.json");
    }

    public AppSettings load() {
        synchronized (lock) {
            if (!Files.exists(path)) {
                return new AppSettings();
            }
            try {
                String content = Files.readString(path);
                AppSettings s = mapper.readValue(content, AppSettings.class);
                return s != null ? s : new AppSettings();
            } catch (IOException e) {
                throw new IllegalStateException("settings: read " + path + ": " + e.getMessage(), e);
            }
        }
    }

    public void save(AppSettings settings) {
        synchronized (lock) {
            try {
                Files.createDirectories(path.getParent());
                String json = mapper.writerWithDefaultPrettyPrinter().writeValueAsString(settings);
                Files.writeString(path, json);
            } catch (IOException e) {
                throw new IllegalStateException("settings: write " + path + ": " + e.getMessage(), e);
            }
        }
    }

    public Path path() {
        return path;
    }
}
