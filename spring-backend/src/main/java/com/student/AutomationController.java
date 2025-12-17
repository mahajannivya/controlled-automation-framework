
package com.student;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class AutomationController {

    @GetMapping("/run")
    public String runAutomation() {
        return "Automation triggered (Rod service runs separately)";
    }
}
