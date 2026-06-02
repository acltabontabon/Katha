package com.katha.config;

import org.springframework.aot.hint.BindingReflectionHintsRegistrar;
import org.springframework.aot.hint.MemberCategory;
import org.springframework.aot.hint.RuntimeHints;
import org.springframework.aot.hint.RuntimeHintsRegistrar;
import org.springframework.context.annotation.Configuration;
import org.springframework.context.annotation.ImportRuntimeHints;

/**
 * GraalVM native-image reflection/resource hints. Spring AOT handles controller binding, but the
 * Jackson (de)serialized records/classes and the bundled SPA assets need explicit hints so they
 * survive native compilation. Build with: {@code JAVA_HOME=<GraalVM 25> mvn -Pnative native:compile}.
 */
@Configuration
@ImportRuntimeHints(KathaRuntimeHints.Hints.class)
public class KathaRuntimeHints {

    static class Hints implements RuntimeHintsRegistrar {

        private static final Class<?>[] REFLECT = {
                // DTOs (wire contract)
                com.katha.dto.ChapterSummaryDTO.class, com.katha.dto.TimeRangeDTO.class,
                com.katha.dto.ChapterRangePayloadDTO.class, com.katha.dto.ChapterSourceDTO.class,
                com.katha.dto.ChapterEvidenceGroupDTO.class, com.katha.dto.ChapterCarryForwardDTO.class,
                com.katha.dto.ChapterNarrativeDTO.class, com.katha.dto.MaterialFragmentDTO.class,
                com.katha.dto.MaterialThreadDTO.class, com.katha.dto.ChapterMaterialDTO.class,
                com.katha.dto.SourceMetadataDTO.class, com.katha.dto.KathaDTO.class,
                com.katha.dto.GenerationDTO.class, com.katha.dto.GenerationDiagnosticsDTO.class,
                com.katha.dto.GenerationStageDiagnosticsDTO.class, com.katha.dto.ActivitySummaryDTO.class,
                com.katha.dto.SetupStatusDTO.class, com.katha.dto.GitHubVerificationDTO.class,
                com.katha.dto.GitLabVerificationDTO.class, com.katha.dto.SourceProviderStateDTO.class,
                com.katha.dto.StartupContextDTO.class, com.katha.dto.LocalAIDiagnosticsDTO.class,
                com.katha.dto.LocalWriterStatusDTO.class, com.katha.dto.OllamaProcessDTO.class,
                // Domain + persisted JSON + settings
                com.katha.domain.Katha.class, com.katha.domain.TimeRange.class,
                com.katha.domain.SourceActivityCounts.class, com.katha.domain.RawActivity.class,
                com.katha.storage.StoryJson.class, com.katha.storage.StoryJson.RangeBlock.class,
                com.katha.store.AppSettings.class, com.katha.store.AppSettings.Window.class,
                com.katha.generation.GenerationProgress.class,
        };

        private final BindingReflectionHintsRegistrar binding = new BindingReflectionHintsRegistrar();

        @Override
        public void registerHints(RuntimeHints hints, ClassLoader classLoader) {
            for (Class<?> type : REFLECT) {
                hints.reflection().registerType(type,
                        MemberCategory.INVOKE_PUBLIC_CONSTRUCTORS,
                        MemberCategory.INVOKE_DECLARED_CONSTRUCTORS,
                        MemberCategory.INVOKE_PUBLIC_METHODS,
                        MemberCategory.INVOKE_DECLARED_METHODS,
                        MemberCategory.DECLARED_FIELDS);
                // Adds record-component reflection + transitive binding surface that Jackson needs to
                // *deserialize* these types in native (records read by hand-built mappers, e.g. StoryJson
                // from SQLite, are invisible to Spring AOT). The member-category registration above is
                // kept for serialization; this hardens the read path.
                binding.registerReflectionHints(hints.reflection(), type);
            }
            // Bundled React SPA served from the classpath.
            hints.resources().registerPattern("static/*");
            hints.resources().registerPattern("static/assets/*");
        }
    }
}
