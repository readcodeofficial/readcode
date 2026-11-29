package warehouse;

/** Moves stock between warehouse locations in a single transaction. */
public final class StockService {
    private final StockDb db;

    public StockService(StockDb db) {
        this.db = db;
    }

    public void transfer(String sku, String from, String to, int quantity) {
        if (quantity <= 0) throw new IllegalArgumentException("quantity must be positive");
        db.inTransaction(() -> {
            Stock source = db.find(sku, from);
            if (source == null) throw new IllegalArgumentException("no stock of " + sku + " at " + from);
            if (source.quantity() < quantity) {
                throw new IllegalStateException("only " + source.quantity() + " of " + sku + " at " + from);
            }
            source.add(-quantity);
            Stock target = db.find(sku, to);
            if (target == null) throw new IllegalArgumentException("unknown location " + to);
            target.add(quantity);
            return null;
        });
    }

    public int onHand(String sku, String location) {
        Stock s = db.find(sku, location);
        return s == null ? 0 : s.quantity();
    }
}
