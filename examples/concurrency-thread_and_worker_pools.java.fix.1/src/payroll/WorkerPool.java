package payroll;

import java.util.concurrent.ArrayBlockingQueue;
import java.util.concurrent.Future;
import java.util.concurrent.RejectedExecutionException;
import java.util.concurrent.ThreadFactory;
import java.util.concurrent.ThreadPoolExecutor;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicInteger;

/**
 * Fixed-size pool with a bounded backlog. Submissions beyond workers + queueCapacity are rejected
 * so the caller can apply backpressure instead of buffering the whole payroll in memory.
 */
public final class WorkerPool {
    private final ThreadPoolExecutor executor;
    private final AtomicInteger submitted = new AtomicInteger();
    private final AtomicInteger rejected = new AtomicInteger();

    public WorkerPool(int workers, int queueCapacity) {
        this.executor = new ThreadPoolExecutor(
                workers, workers, 0L, TimeUnit.MILLISECONDS,
                new ArrayBlockingQueue<>(queueCapacity),
                namedThreads("payroll-worker"),
                new ThreadPoolExecutor.AbortPolicy());
    }

    private static ThreadFactory namedThreads(String prefix) {
        AtomicInteger counter = new AtomicInteger();
        return runnable -> {
            Thread t = new Thread(runnable, prefix + "-" + counter.incrementAndGet());
            t.setDaemon(true);
            return t;
        };
    }

    public Future<Long> submit(PayrollJob job) {
        try {
            Future<Long> future = executor.submit(() -> execute(job));
            submitted.incrementAndGet();
            return future;
        } catch (RejectedExecutionException e) {
            rejected.incrementAndGet();
            throw e;
        }
    }

    private long execute(PayrollJob job) throws Exception {
        if (!job.isSystem()) {
            JobContext.enter(job.companyId(), job.id());
        }
        long result = job.task().run();
        JobContext.exit();
        return result;
    }

    public boolean shutdown(long timeoutMillis) throws InterruptedException {
        executor.shutdown();
        if (executor.awaitTermination(timeoutMillis, TimeUnit.MILLISECONDS)) {
            return true;
        }
        executor.shutdownNow();
        return executor.awaitTermination(timeoutMillis, TimeUnit.MILLISECONDS);
    }

    public int submittedCount() {
        return submitted.get();
    }

    public int rejectedCount() {
        return rejected.get();
    }

    public int queuedCount() {
        return executor.getQueue().size();
    }
}
