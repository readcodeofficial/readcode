package payroll;

import java.util.ArrayDeque;
import java.util.Deque;
import java.util.List;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.Future;
import java.util.concurrent.RejectedExecutionException;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;

/**
 * Drives a batch of jobs through the pool: submits them, applies backpressure when the pool is full,
 * waits for each result with the job's own timeout, retries failures, and reports into the collector.
 */
public final class BatchRunner {

    private record Pending(PayrollJob job, Future<Long> future, int attempt) {
    }

    private final WorkerPool pool;
    private final ResultCollector collector;
    private final Deque<Pending> pending = new ArrayDeque<>();

    public BatchRunner(WorkerPool pool, ResultCollector collector) {
        this.pool = pool;
        this.collector = collector;
    }

    public void run(List<PayrollJob> jobs) {
        for (PayrollJob job : jobs) {
            enqueue(job, 1);
        }
        while (!pending.isEmpty()) {
            settle(pending.poll());
        }
    }

    private void enqueue(PayrollJob job, int attempt) {
        while (true) {
            try {
                pending.add(new Pending(job, pool.submit(job), attempt));
                return;
            } catch (RejectedExecutionException e) {
                Pending oldest = pending.poll();
                if (oldest == null) {
                    collector.rejected(job, attempt);
                    return;
                }
                settle(oldest);
            }
        }
    }

    private void settle(Pending p) {
        PayrollJob job = p.job();
        try {
            long cents = p.future().get(job.timeoutMillis(), TimeUnit.MILLISECONDS);
            collector.completed(job, p.attempt(), cents);
        } catch (TimeoutException e) {
            p.future().cancel(true);
            collector.timedOut(job, p.attempt());
        } catch (ExecutionException e) {
            if (p.attempt() < job.maxAttempts()) {
                enqueue(job, p.attempt() + 1);
            } else {
                collector.failed(job, p.attempt(), e.getCause());
            }
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            p.future().cancel(true);
            collector.failed(job, p.attempt(), e);
        }
    }
}
