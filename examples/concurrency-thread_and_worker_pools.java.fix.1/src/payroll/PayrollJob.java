package payroll;

/**
 * One unit of work for the payroll batch: compute a payslip, push a bank transfer, reconcile a ledger.
 * Jobs with a null companyId are system jobs that are not scoped to any tenant.
 */
public record PayrollJob(String id, String companyId, Task task, long timeoutMillis, int maxAttempts) {

    @FunctionalInterface
    public interface Task {
        /** Returns the amount in cents that the job paid out or reconciled. */
        long run() throws Exception;
    }

    public PayrollJob {
        if (id == null || id.isBlank()) {
            throw new IllegalArgumentException("job id is required");
        }
        if (task == null) {
            throw new IllegalArgumentException("task is required");
        }
        if (timeoutMillis <= 0) {
            throw new IllegalArgumentException("timeoutMillis must be positive");
        }
        if (maxAttempts < 1) {
            throw new IllegalArgumentException("maxAttempts must be at least 1");
        }
    }

    public static PayrollJob forCompany(String id, String companyId, Task task, long timeoutMillis, int maxAttempts) {
        if (companyId == null || companyId.isBlank()) {
            throw new IllegalArgumentException("companyId is required for tenant jobs");
        }
        return new PayrollJob(id, companyId, task, timeoutMillis, maxAttempts);
    }

    public static PayrollJob system(String id, Task task, long timeoutMillis) {
        return new PayrollJob(id, null, task, timeoutMillis, 1);
    }

    public boolean isSystem() {
        return companyId == null;
    }
}
