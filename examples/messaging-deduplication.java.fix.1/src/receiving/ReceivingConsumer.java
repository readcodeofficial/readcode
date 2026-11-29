package receiving;

import java.util.HashSet;
import java.util.Set;

/** Applies "goods received" messages from the warehouse feed to the stock ledger. */
public final class ReceivingConsumer {
    private final StockLedger ledger;
    private final Set<Delivery> processed = new HashSet<>();

    public ReceivingConsumer(StockLedger ledger) {
        this.ledger = ledger;
    }

    /** Returns true if the message changed the ledger, false if it was a duplicate. */
    public boolean handle(Delivery delivery) {
        if (!processed.add(delivery)) {
            return false;
        }
        ledger.receive(delivery.sku(), delivery.quantity());
        return true;
    }

    /** Consumes everything currently queued and returns how many messages were applied. */
    public int drain(MessageBroker broker) {
        int applied = 0;
        Delivery delivery;
        while ((delivery = broker.poll()) != null) {
            if (handle(delivery)) {
                applied++;
            }
            broker.ack(delivery);
        }
        return applied;
    }
}
