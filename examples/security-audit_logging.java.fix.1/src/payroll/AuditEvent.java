package payroll;

import java.time.Instant;

public record AuditEvent(Instant at, String actor, String action, String target, Outcome outcome, String detail) {

    public enum Outcome { SUCCESS, DENIED, FAILED }
}
