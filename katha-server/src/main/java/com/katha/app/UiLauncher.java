package com.katha.app;

import java.io.File;
import java.util.List;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.boot.context.event.ApplicationReadyEvent;
import org.springframework.context.event.EventListener;
import org.springframework.stereotype.Component;

/**
 * Opens the bundled UI when the server is ready, so the single native binary behaves like a desktop
 * app without an Electron shell. Prefers a Chromium {@code --app} window (chromeless, no address
 * bar) for a native-app feel and falls back to the OS default browser.
 *
 * <p>Uses {@link ProcessBuilder} rather than {@code java.awt.Desktop}: in the GraalVM native image
 * AWT has no backing library and {@code Desktop.browse} fails with an {@code UnsatisfiedLinkError}.
 *
 * <p>Disable with {@code katha.ui.open-on-startup=false} (e.g. for headless/server runs).
 */
@Component
public class UiLauncher {

    private static final Logger log = LoggerFactory.getLogger(UiLauncher.class);

    /** Chromium browsers that support {@code --app=URL}, in preference order, per OS. */
    private static final List<String> MACOS_APP_BROWSERS = List.of(
            "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
            "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
            "/Applications/Chromium.app/Contents/MacOS/Chromium",
            "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser");

    private final boolean openOnStartup;
    private final int port;

    public UiLauncher(
            @Value("${katha.ui.open-on-startup:true}") boolean openOnStartup,
            @Value("${server.port:8765}") int port) {
        this.openOnStartup = openOnStartup;
        this.port = port;
    }

    @EventListener(ApplicationReadyEvent.class)
    public void openUi() {
        if (!openOnStartup) {
            return;
        }
        String url = "http://localhost:" + port;
        String os = System.getProperty("os.name", "").toLowerCase();
        if (os.contains("mac")) {
            for (String browser : MACOS_APP_BROWSERS) {
                if (new File(browser).canExecute() && launch(browser, "--app=" + url)) {
                    return;
                }
            }
            launch("open", url);
        } else if (os.contains("win")) {
            // cmd start needs an empty title arg before the URL.
            if (!launch("cmd", "/c", "start", "", url)) {
                launch("rundll32", "url.dll,FileProtocolHandler", url);
            }
        } else {
            launch("xdg-open", url);
        }
    }

    private boolean launch(String... cmd) {
        try {
            new ProcessBuilder(cmd)
                    .redirectOutput(ProcessBuilder.Redirect.DISCARD)
                    .redirectError(ProcessBuilder.Redirect.DISCARD)
                    .start();
            log.info("Opened UI via: {}", cmd[0]);
            return true;
        } catch (Exception e) {
            log.debug("UI launch via {} failed: {}", cmd[0], e.getMessage());
            return false;
        }
    }
}
