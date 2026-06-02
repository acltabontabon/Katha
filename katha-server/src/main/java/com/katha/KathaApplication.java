package com.katha;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

/**
 * Katha — local-first developer journal.
 *
 * <p>Spring Boot backend (replacing the original Go + Wails app). Serves a REST + SSE API and the
 * bundled React frontend as static resources on http://localhost:8765, and opens the browser on
 * startup so it behaves like a desktop app.
 */
@SpringBootApplication
public class KathaApplication {

    public static void main(String[] args) {
        SpringApplication.run(KathaApplication.class, args);
    }
}
