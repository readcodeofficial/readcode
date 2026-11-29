package support;

import java.util.HashMap;
import java.util.Map;
import java.util.Optional;

public class InMemoryTicketStore implements TicketStore {

    private final Map<String, Ticket> rows = new HashMap<>();
    private int reads;

    @Override
    public Optional<Ticket> find(String tenantId, long number) {
        reads++;
        return Optional.ofNullable(rows.get(tenantId + "/" + number));
    }

    @Override
    public void save(Ticket ticket) {
        rows.put(ticket.tenantId() + "/" + ticket.number(), ticket);
    }

    public int reads() {
        return reads;
    }
}
