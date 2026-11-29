package billing;

import java.io.IOException;

/** Consumes "orderId,amountInCents" messages and sends each refund to the gateway. */
public final class RefundWorker {
    private final Broker broker;
    private final RefundGateway gateway;
    private final int maxAttempts;

    public RefundWorker(Broker broker, RefundGateway gateway, int maxAttempts) {
        this.broker = broker;
        this.gateway = gateway;
        this.maxAttempts = maxAttempts;
    }

    /** Handles at most one message. Returns false when nothing was ready. */
    public boolean pollOnce() {
        Delivery d = broker.receive();
        if (d == null) return false;
        try {
            String[] parts = d.body().split(",");
            gateway.refund(parts[0].trim(), Long.parseLong(parts[1].trim()));
            broker.ack(d.id());
        } catch (IOException e) {
            if (d.attempt() >= maxAttempts) {
                broker.deadLetter(d.id(), e.getMessage());
            } else {
                broker.nack(d.id());
            }
        }
        return true;
    }

    /** Polls until the queue is empty or the safety limit is hit; returns how many messages were handled. */
    public int drain(int limit) {
        int handled = 0;
        while (handled < limit && pollOnce()) handled++;
        return handled;
    }
}
