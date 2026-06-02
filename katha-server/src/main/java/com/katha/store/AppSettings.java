package com.katha.store;

import com.fasterxml.jackson.annotation.JsonAutoDetect;
import com.fasterxml.jackson.annotation.JsonInclude;
import java.util.ArrayList;
import java.util.List;

/**
 * Persisted, non-secret application settings (mirrors Go {@code store.AppSettings}). Serialized to
 * {@code ~/Library/Application Support/Katha/settings.json}. Mutable because the app updates fields
 * across setup/source flows; fields default to non-null so the on-disk shape matches the Go writer.
 */
@JsonAutoDetect(fieldVisibility = JsonAutoDetect.Visibility.ANY,
        getterVisibility = JsonAutoDetect.Visibility.NONE,
        isGetterVisibility = JsonAutoDetect.Visibility.NONE)
@JsonInclude(JsonInclude.Include.ALWAYS)
public class AppSettings {

    // NOTE: wrapper Boolean (not primitive) and non-null defaults. Jackson 3 sets fields via
    // MethodHandle; on GraalVM native the adaptation to a *primitive* boolean setter corrupts the
    // value (Boolean -> Integer), so reading settings.json fails. Boolean wrappers sidestep that
    // primitive adaptation; the `= false` defaults keep the on-disk shape under @JsonInclude(ALWAYS).
    public Boolean setupCompleted = false;
    public Boolean localAIReady = false;
    public Boolean githubConnected = false;
    public String selectedDefaultRange = "";
    public String modelName = "";
    public String githubUsername = "";
    public String githubAvatarUrl = "";
    public String lastLocalAIReadyAt = "";
    public String lastLocalAIReadyModel = "";
    public Window window = new Window();

    /** "github" or "gitlab" (single active source). */
    public String activeSourceProvider = "";

    public Boolean gitlabConnected = false;
    public String gitlabHost = "";
    public String gitlabUsername = "";
    public String gitlabAvatarUrl = "";
    public String gitlabScope = "";
    public String gitlabGroupPath = "";
    public List<String> gitlabProjectPaths = new ArrayList<>();
    public Boolean gitlabIncludeArchived = false;
    public Boolean gitlabSkipMergeRequests = false;
    public Boolean gitlabSkipIssues = false;
    public String gitlabCommitEmailAliases = "";

    public static class Window {
        public int width;
        public int height;
        public int x;
        public int y;
    }
}
