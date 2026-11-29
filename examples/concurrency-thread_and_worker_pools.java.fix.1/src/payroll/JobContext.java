package payroll;

/**
 * Identifies the tenant and job that the current thread is working for, so that deep helpers
 * (audit logging, metrics) do not need the ids threaded through every call.
 */
public final class JobContext {
    private static final ThreadLocal<String> COMPANY = new ThreadLocal<>();
    private static final ThreadLocal<String> JOB = new ThreadLocal<>();

    private JobContext() {
    }

    public static void enter(String companyId, String jobId) {
        COMPANY.set(companyId);
        JOB.set(jobId);
    }

    public static void exit() {
        COMPANY.remove();
        JOB.remove();
    }

    /** The tenant of the job running on this thread, or null when there is none. */
    public static String company() {
        return COMPANY.get();
    }

    public static String jobId() {
        return JOB.get();
    }
}
