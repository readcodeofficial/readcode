package payouts;

public final class PayoutService {
    private final BankRail rail;
    private final IdempotencyStore store;

    public PayoutService(BankRail rail, IdempotencyStore store) {
        this.rail = rail;
        this.store = store;
    }

    /**
     * POST /payouts. 201 on success, 400 for a bad request, 422 when the
     * Idempotency-Key was already used for a different request.
     */
    public PayoutResponse submit(String idempotencyKey, PayoutRequest request) {
        if (idempotencyKey == null || idempotencyKey.isBlank()) {
            return new PayoutResponse(400, null, false);
        }
        if (request.amountCents() <= 0 || request.currency() == null || request.currency().length() != 3) {
            return new PayoutResponse(400, null, false);
        }
        String fingerprint = fingerprint(request);
        IdempotencyStore.Entry prior = store.find(idempotencyKey);
        if (prior != null) {
            if (prior.fingerprint() == fingerprint) {
                return prior.response().asReplay();
            }
            return new PayoutResponse(422, null, false);
        }
        String payoutId = rail.send(request);
        PayoutResponse response = new PayoutResponse(201, payoutId, false);
        store.save(idempotencyKey, fingerprint, response);
        return response;
    }

    private static String fingerprint(PayoutRequest request) {
        return String.join("|", request.accountId(), String.valueOf(request.amountCents()), request.currency());
    }
}
