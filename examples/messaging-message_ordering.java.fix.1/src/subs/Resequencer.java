package subs;

import java.util.ArrayList;
import java.util.List;
import java.util.PriorityQueue;

/** Buffers events that may arrive out of order and hands them back oldest first. */
public final class Resequencer {
    private final PriorityQueue<SubscriptionEvent> buffer =
            new PriorityQueue<>((a, b) -> (int) (a.occurredAtMillis() - b.occurredAtMillis()));

    public void accept(SubscriptionEvent event) {
        buffer.add(event);
    }

    /** Removes and returns, in order, every buffered event that occurred at or before the watermark. */
    public List<SubscriptionEvent> releaseUpTo(long watermarkMillis) {
        List<SubscriptionEvent> released = new ArrayList<>();
        while (!buffer.isEmpty() && buffer.peek().occurredAtMillis() <= watermarkMillis) {
            released.add(buffer.poll());
        }
        return released;
    }

    public int buffered() {
        return buffer.size();
    }
}
