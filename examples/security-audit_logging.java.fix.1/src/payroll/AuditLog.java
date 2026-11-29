package payroll;

public interface AuditLog {

    void record(AuditEvent event);
}
