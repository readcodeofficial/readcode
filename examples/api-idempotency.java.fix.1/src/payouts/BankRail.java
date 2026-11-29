package payouts;

import java.util.ArrayList;
import java.util.List;

/** In-memory stand-in for the bank transfer API. */
public final class BankRail {
    private final List<PayoutRequest> sent = new ArrayList<>();

    public String send(PayoutRequest request) {
        sent.add(request);
        return "po_" + sent.size();
    }

    public List<PayoutRequest> sent() {
        return List.copyOf(sent);
    }

    public long totalSentCents() {
        long total = 0;
        for (PayoutRequest request : sent) {
            total += request.amountCents();
        }
        return total;
    }
}
