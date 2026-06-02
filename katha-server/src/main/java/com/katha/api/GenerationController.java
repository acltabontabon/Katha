package com.katha.api;

import com.katha.app.GenerationService;
import org.springframework.http.MediaType;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.servlet.mvc.method.annotation.SseEmitter;

/**
 * Chapter generation. {@code POST /api/write-katha} returns an SSE stream of progress events; the
 * terminal {@code complete} event carries the saved chapter (replacing the Wails WriteKatha return +
 * katha:generation-progress event).
 */
@RestController
@RequestMapping("/api")
public class GenerationController {

    private final GenerationService generation;

    public GenerationController(GenerationService generation) {
        this.generation = generation;
    }

    public record WriteKathaRequest(String preset, String from, String to, String mockTheme) {
    }

    @PostMapping(value = "/write-katha", produces = MediaType.TEXT_EVENT_STREAM_VALUE)
    public SseEmitter writeKatha(@RequestBody WriteKathaRequest req) {
        // Generation can take minutes; give the emitter a generous timeout.
        SseEmitter emitter = new SseEmitter(10 * 60 * 1000L);
        generation.writeKatha(req.preset(), req.from(), req.to(), req.mockTheme(), emitter);
        return emitter;
    }
}
