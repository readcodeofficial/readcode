package courier;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.function.Consumer;

/** Fan-out of courier positions to whoever is watching that courier. */
public final class PositionFeed {
    private final Map<String, List<Consumer<Position>>> listeners = new HashMap<>();
    private int errors;

    public synchronized void subscribe(String courierId, Consumer<Position> listener) {
        Consumer<Position> guarded = p -> {
            try {
                listener.accept(p);
            } catch (RuntimeException e) {
                recordError();
            }
        };
        listeners.computeIfAbsent(courierId, k -> new ArrayList<>()).add(guarded);
    }

    public synchronized void unsubscribe(String courierId, Consumer<Position> listener) {
        List<Consumer<Position>> list = listeners.get(courierId);
        if (list == null) return;
        list.remove(listener);
        if (list.isEmpty()) listeners.remove(courierId);
    }

    public void publish(Position position) {
        List<Consumer<Position>> snapshot;
        synchronized (this) {
            snapshot = new ArrayList<>(listeners.getOrDefault(position.courierId(), List.of()));
        }
        for (Consumer<Position> l : snapshot) l.accept(position);
    }

    private synchronized void recordError() {
        errors++;
    }

    public synchronized int errorCount() {
        return errors;
    }

    public synchronized int listenerCount() {
        int n = 0;
        for (List<Consumer<Position>> list : listeners.values()) n += list.size();
        return n;
    }
}
