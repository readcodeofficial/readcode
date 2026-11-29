package warehouse;

import java.util.HashMap;
import java.util.Map;
import java.util.function.Supplier;

/** In-memory stand-in for the stock database used by integration tests: rows plus all-or-nothing transactions. */
public final class StockDb {
    private Map<String, Stock> rows = new HashMap<>();

    private static String key(String sku, String location) {
        return sku + "@" + location;
    }

    public void insert(Stock stock) {
        rows.put(key(stock.sku(), stock.location()), stock);
    }

    public Stock find(String sku, String location) {
        return rows.get(key(sku, location));
    }

    public int total(String sku) {
        int sum = 0;
        for (Stock s : rows.values()) if (s.sku().equals(sku)) sum += s.quantity();
        return sum;
    }

    /** Runs the work; if it throws, every change made inside it is undone and the exception is rethrown. */
    public <T> T inTransaction(Supplier<T> work) {
        Map<String, Stock> snapshot = new HashMap<>(rows);
        try {
            return work.get();
        } catch (RuntimeException e) {
            rows = snapshot;
            throw e;
        }
    }
}
