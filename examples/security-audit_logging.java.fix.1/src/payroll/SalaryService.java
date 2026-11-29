package payroll;

import java.time.Clock;
import java.util.NoSuchElementException;
import java.util.Set;

public class SalaryService {

    public record Principal(String name, Set<String> roles) {}

    private final InMemorySalaryStore store;
    private final AuditLog audit;
    private final Clock clock;

    public SalaryService(InMemorySalaryStore store, AuditLog audit, Clock clock) {
        this.store = store;
        this.audit = audit;
        this.clock = clock;
    }

    public void changeSalary(Principal actor, String employeeId, long newSalaryCents) {
        if (!actor.roles().contains("HR_ADMIN")) {
            throw new SecurityException("actor lacks HR_ADMIN");
        }
        long old = store.salary(employeeId)
                .orElseThrow(() -> new NoSuchElementException("no employee " + employeeId));
        store.update(employeeId, newSalaryCents);
        record(actor, employeeId, AuditEvent.Outcome.SUCCESS, old + " -> " + newSalaryCents);
    }

    private void record(Principal actor, String target, AuditEvent.Outcome outcome, String detail) {
        audit.record(new AuditEvent(clock.instant(), actor.name(), "salary.change", target, outcome, detail));
    }
}
