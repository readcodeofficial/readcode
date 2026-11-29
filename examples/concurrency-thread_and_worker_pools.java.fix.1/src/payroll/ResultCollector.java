package payroll;

import java.util.Map;
import java.util.concurrent.ConcurrentSkipListMap;

/** Thread-safe record of how every job in a batch ended. */
public final class ResultCollector {

    public enum Status { COMPLETED, FAILED, TIMED_OUT, REJECTED }

    public record JobResult(String jobId, Status status, int attempts, long cents, String error) {
    }

    private final Map<String, JobResult> results = new ConcurrentSkipListMap<>();

    public void completed(PayrollJob job, int attempts, long cents) {
        results.put(job.id(), new JobResult(job.id(), Status.COMPLETED, attempts, cents, null));
    }

    public void failed(PayrollJob job, int attempts, Throwable cause) {
        String message = cause == null ? "unknown" : cause.getClass().getSimpleName() + ": " + cause.getMessage();
        results.put(job.id(), new JobResult(job.id(), Status.FAILED, attempts, 0, message));
    }

    public void timedOut(PayrollJob job, int attempts) {
        results.put(job.id(), new JobResult(job.id(), Status.TIMED_OUT, attempts, 0,
                "no result after " + job.timeoutMillis() + "ms"));
    }

    public void rejected(PayrollJob job, int attempts) {
        results.put(job.id(), new JobResult(job.id(), Status.REJECTED, attempts, 0, "pool did not accept the job"));
    }

    public JobResult get(String jobId) {
        return results.get(jobId);
    }

    public int count(Status status) {
        int n = 0;
        for (JobResult r : results.values()) {
            if (r.status() == status) {
                n++;
            }
        }
        return n;
    }

    public long totalPaidCents() {
        long total = 0;
        for (JobResult r : results.values()) {
            if (r.status() == Status.COMPLETED) {
                total += r.cents();
            }
        }
        return total;
    }

    public int size() {
        return results.size();
    }

    public String report() {
        StringBuilder sb = new StringBuilder();
        for (JobResult r : results.values()) {
            sb.append(r.jobId()).append(" ").append(r.status()).append(" attempts=").append(r.attempts());
            if (r.error() != null) {
                sb.append(" error=").append(r.error());
            }
            sb.append("\n");
        }
        return sb.toString();
    }
}
