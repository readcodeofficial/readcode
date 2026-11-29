package receiving;

public record Delivery(String messageId, int attempt, String sku, int quantity) {
    public Delivery redelivered() {
        return new Delivery(messageId, attempt + 1, sku, quantity);
    }
}
