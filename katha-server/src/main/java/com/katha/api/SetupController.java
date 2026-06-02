package com.katha.api;

import com.katha.app.SetupService;
import com.katha.app.StartupService;
import com.katha.dto.LocalWriterStatusDTO;
import com.katha.dto.SetupStatusDTO;
import com.katha.dto.StartupContextDTO;
import java.io.IOException;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.servlet.mvc.method.annotation.SseEmitter;

/** Local-AI setup + startup context endpoints. */
@RestController
@RequestMapping("/api")
public class SetupController {

    private static final Logger log = LoggerFactory.getLogger(SetupController.class);

    private final SetupService setup;
    private final StartupService startup;

    public SetupController(SetupService setup, StartupService startup) {
        this.setup = setup;
        this.startup = startup;
    }

    public record RunSetupRequest(String modelName) {
    }

    public record ValueRequest(String value) {
    }

    @GetMapping("/setup/status")
    public SetupStatusDTO status() {
        return setup.getSetupStatus();
    }

    @GetMapping("/setup/local-writer")
    public LocalWriterStatusDTO localWriter() {
        return setup.checkLocalWriter();
    }

    @GetMapping("/startup")
    public StartupContextDTO startupContext() {
        return startup.getStartupContext();
    }

    // Streams katha:setup-progress as SetupStatusDTO events; the last event is the final status.
    @PostMapping(value = "/setup/run", produces = MediaType.TEXT_EVENT_STREAM_VALUE)
    public SseEmitter run(@RequestBody(required = false) RunSetupRequest req) {
        SseEmitter emitter = new SseEmitter(35 * 60 * 1000L);
        String modelName = req == null ? null : req.modelName();
        Thread.ofVirtual().name("katha-setup").start(() -> {
            try {
                setup.runSetup(modelName, status -> send(emitter, status));
            } catch (Exception e) {
                log.warn("setup failed: {}", e.getMessage());
            } finally {
                emitter.complete();
            }
        });
        return emitter;
    }

    private static void send(SseEmitter emitter, SetupStatusDTO status) {
        try {
            emitter.send(status);
        } catch (IOException | IllegalStateException e) {
            // client disconnected
        }
    }

    @PostMapping("/setup/test")
    public SetupStatusDTO test() {
        return setup.runModelTest();
    }

    @PostMapping("/setup/default-range")
    public ResponseEntity<Void> defaultRange(@RequestBody ValueRequest req) {
        setup.setSelectedDefaultRange(req.value());
        return ResponseEntity.noContent().build();
    }

    @PostMapping("/setup/writer-model")
    public ResponseEntity<Void> writerModel(@RequestBody ValueRequest req) {
        setup.setWriterModel(req.value());
        return ResponseEntity.noContent().build();
    }

    @PostMapping("/setup/open-github-token")
    public ResponseEntity<Void> openGitHubToken() {
        setup.openGitHubTokenSettings();
        return ResponseEntity.noContent().build();
    }
}
