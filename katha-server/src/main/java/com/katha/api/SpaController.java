package com.katha.api;

import org.springframework.stereotype.Controller;
import org.springframework.web.bind.annotation.GetMapping;

/**
 * Forwards client-side routes to the React {@code index.html} so deep links work when the built
 * frontend is served from {@code classpath:/static}. API and asset (dotted) paths are excluded.
 */
@Controller
public class SpaController {

    @GetMapping(value = {"/", "/{path:[^.]*}", "/{path:^(?!api$).*}/{sub:[^.]*}"})
    public String forward() {
        return "forward:/index.html";
    }
}
