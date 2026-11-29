package billing;

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Deque;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/** A tiny broker: a ready queue, an in-flight set, and a dead-letter queue for messages given up on. */
public final class Broker {
    public record DeadLetter(String body, int attempts, String reason) {
    }

    private final Deque<Delivery> ready = new ArrayDeque<>();
    private final Map<Long, Delivery> inFlight = new HashMap<>();
    private final List<DeadLetter> dead = new ArrayList<>();
    private long nextId = 1;

    public synchronized long publish(String body) {
        long id = nextId++;
        ready.addLast(new Delivery(id, body, 1));
        return id;
    }

    public synchronized Delivery receive() {
        Delivery d = ready.pollFirst();
        if (d != null) inFlight.put(d.id(), d);
        return d;
    }

    public synchronized void ack(long id) {
        take(id);
    }

    public synchronized void nack(long id) {
        Delivery d = take(id);
        ready.addLast(new Delivery(d.id(), d.body(), d.attempt() + 1));
    }

    /** Moves an in-flight message to the dead-letter queue so it is no longer redelivered. */
    public synchronized void deadLetter(long id, String reason) {
        Delivery d = take(id);
        dead.add(new DeadLetter(d.body(), d.attempt(), reason));
    }

    private Delivery take(long id) {
        Delivery d = inFlight.remove(id);
        if (d == null) throw new IllegalStateException("not in flight: " + id);
        return d;
    }

    public synchronized List<DeadLetter> deadLetters() {
        return List.copyOf(dead);
    }

    public synchronized int readyCount() {
        return ready.size();
    }

    public synchronized int inFlightCount() {
        return inFlight.size();
    }
}
