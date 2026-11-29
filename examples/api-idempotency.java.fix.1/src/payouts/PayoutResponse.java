package payouts;

public record PayoutResponse(int status, String payoutId, boolean replayed) {
    public PayoutResponse asReplay() {
        return new PayoutResponse(status, payoutId, true);
    }
}
