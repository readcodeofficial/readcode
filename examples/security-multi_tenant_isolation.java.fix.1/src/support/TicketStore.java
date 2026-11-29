package support;

import java.util.Optional;

public interface TicketStore {

    Optional<Ticket> find(String tenantId, long number);

    void save(Ticket ticket);
}
