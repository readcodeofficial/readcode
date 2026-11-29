package receiving;

import java.util.ArrayDeque;
import java.util.Deque;
import java.util.LinkedHashMap;
import java.util.Map;

/** At-least-once broker: anything delivered but not acknowledged is delivered again. */
public final class MessageBroker {
    private final Deque<Delivery> queue = new ArrayDeque<>();
    private final Map<String, Delivery> inFlight = new LinkedHashMap<>();

    public void publish(String messageId, String sku, int quantity) {
        queue.add(new Delivery(messageId, 1, sku, quantity));
    }

    public Delivery poll() {
        Delivery next = queue.poll();
        if (next != null) {
            inFlight.put(next.messageId(), next);
        }
        return next;
    }

    public void ack(Delivery delivery) {
        inFlight.remove(delivery.messageId());
    }

    /** Called when a consumer's visibility timeout elapses without an ack. */
    public void redeliverUnacked() {
        for (Delivery d : inFlight.values()) {
            queue.add(d.redelivered());
        }
        inFlight.clear();
    }

    public int pending() {
        return queue.size();
    }
}
