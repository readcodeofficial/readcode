package payouts;

public record PayoutRequest(String accountId, long amountCents, String currency) {}
