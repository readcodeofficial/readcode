package auth;

import java.time.Clock;
import java.time.Duration;
import java.time.Instant;
import java.util.HashMap;
import java.util.Map;

/** Issues short-lived one-time login codes by email and verifies them. */
public final class OtpService {
    private static final Duration TTL = Duration.ofMinutes(5);
    private static final int MAX_FAILURES = 3;

    private record Issued(String code, Instant expiresAt, int failures) {
    }

    private final Clock clock;
    private final CodeGenerator generator;
    private final Mailer mailer;
    private final Map<String, Issued> issued = new HashMap<>();

    public OtpService(Clock clock, CodeGenerator generator, Mailer mailer) {
        this.clock = clock;
        this.generator = generator;
        this.mailer = mailer;
    }

    public void issue(String email) {
        String code = generator.next();
        issued.put(email, new Issued(code, clock.instant().plus(TTL), 0));
        mailer.send(email, code);
    }

    /** True when the code matches the latest one issued to this email and has not expired. A code works once. */
    public boolean verify(String email, String code) {
        Issued entry = issued.get(email);
        if (entry == null) return false;
        if (Instant.now().isAfter(entry.expiresAt())) {
            issued.remove(email);
            return false;
        }
        if (!entry.code().equals(code)) {
            int failures = entry.failures() + 1;
            if (failures >= MAX_FAILURES) {
                issued.remove(email);
            } else {
                issued.put(email, new Issued(entry.code(), entry.expiresAt(), failures));
            }
            return false;
        }
        issued.remove(email);
        return true;
    }
}
