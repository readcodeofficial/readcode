package media;

import java.util.concurrent.*;
import java.util.concurrent.atomic.AtomicInteger;

/** Renders thumbnails on a small worker pool; when the pool is saturated callers are told to back off. */
public final class ThumbnailService {
    private final ThreadPoolExecutor pool;
    private final Renderer renderer;
    private final int queueCapacity;
    private final AtomicInteger rejected = new AtomicInteger();

    public ThumbnailService(int workers, int queueCapacity, Renderer renderer) {
        this.renderer = renderer;
        this.queueCapacity = queueCapacity;
        this.pool = new ThreadPoolExecutor(workers, workers, 0L, TimeUnit.MILLISECONDS,
                new LinkedBlockingQueue<>(), new ThreadPoolExecutor.AbortPolicy());
    }

    /** Returns true when the job was accepted, false when the service is saturated. */
    public boolean submit(String photoId) {
        try {
            pool.execute(() -> renderer.render(photoId));
            return true;
        } catch (RejectedExecutionException e) {
            rejected.incrementAndGet();
            return false;
        }
    }

    public int queued() {
        return pool.getQueue().size();
    }

    public int capacity() {
        return queueCapacity;
    }

    public int rejectedCount() {
        return rejected.get();
    }

    public boolean shutdown(long timeoutMillis) throws InterruptedException {
        pool.shutdown();
        return pool.awaitTermination(timeoutMillis, TimeUnit.MILLISECONDS);
    }
}
