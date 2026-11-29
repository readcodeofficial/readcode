package receiving;

import java.util.HashMap;
import java.util.Map;

public final class StockLedger {
    private final Map<String, Integer> onHand = new HashMap<>();

    public void receive(String sku, int quantity) {
        if (quantity <= 0) {
            throw new IllegalArgumentException("quantity must be positive");
        }
        onHand.merge(sku, quantity, Integer::sum);
    }

    public int onHand(String sku) {
        return onHand.getOrDefault(sku, 0);
    }
}
