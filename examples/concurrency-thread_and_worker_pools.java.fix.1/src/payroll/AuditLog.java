package payroll;

import java.util.ArrayList;
import java.util.List;

/** Append-only audit trail. Every entry is stamped with the tenant of the job that wrote it. */
public final class AuditLog {

    public record Entry(String company, String jobId, String message) {
        @Override
        public String toString() {
            return "[" + company + "/" + jobId + "] " + message;
        }
    }

    public static final String SYSTEM = "system";

    private final List<Entry> entries = new ArrayList<>();

    public synchronized void record(String message) {
        String company = JobContext.company();
        String jobId = JobContext.jobId();
        entries.add(new Entry(company == null ? SYSTEM : company, jobId == null ? "-" : jobId, message));
    }

    public synchronized List<Entry> entries() {
        return List.copyOf(entries);
    }

    public synchronized List<Entry> entriesFor(String company) {
        List<Entry> matching = new ArrayList<>();
        for (Entry e : entries) {
            if (e.company().equals(company)) {
                matching.add(e);
            }
        }
        return matching;
    }

    public synchronized List<Entry> entriesForJob(String jobId) {
        List<Entry> matching = new ArrayList<>();
        for (Entry e : entries) {
            if (jobId.equals(e.jobId())) {
                matching.add(e);
            }
        }
        return matching;
    }
}
