package support;

import java.util.HashMap;
import java.util.Map;
import java.util.Optional;

public class TicketService {

    private final TicketStore store;
    private final Map<String, Ticket> cache = new HashMap<>();

    public TicketService(TicketStore store) {
        this.store = store;
    }

    public Optional<Ticket> get(String tenantId, long number) {
        String key = key(tenantId, number);
        Ticket cached = cache.get(key);
        if (cached != null) {
            return Optional.of(cached);
        }
        Optional<Ticket> loaded = store.find(tenantId, number);
        loaded.ifPresent(ticket -> cache.put(key, ticket));
        return loaded;
    }

    public boolean updateStatus(String tenantId, long number, String status) {
        Optional<Ticket> current = store.find(tenantId, number);
        if (current.isEmpty()) {
            return false;
        }
        Ticket updated = current.get().withStatus(status);
        store.save(updated);
        cache.put(key(tenantId, number), updated);
        return true;
    }

    private static String key(String tenantId, long number) {
        return Long.toString(number);
    }
}
