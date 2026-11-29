package billing;

import java.io.IOException;

/** Sends a refund to the payment provider; throws when the provider cannot be reached. */
public interface RefundGateway {
    void refund(String orderId, long cents) throws IOException;
}
