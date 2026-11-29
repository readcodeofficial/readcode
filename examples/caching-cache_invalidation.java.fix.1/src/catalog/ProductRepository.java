package catalog;

import java.util.HashMap;
import java.util.Map;
import java.util.Optional;

public final class ProductRepository {
    private record Row(long priceCents, Map<String, String> names) {}

    private final Map<String, Row> rows = new HashMap<>();
    private int reads;

    public void put(String sku, long priceCents, Map<String, String> names) {
        rows.put(sku, new Row(priceCents, Map.copyOf(names)));
    }

    public void updatePrice(String sku, long priceCents) {
        Row row = rows.get(sku);
        if (row == null) {
            throw new IllegalArgumentException("unknown sku " + sku);
        }
        rows.put(sku, new Row(priceCents, row.names()));
    }

    public void updateName(String sku, String locale, String name) {
        Row row = rows.get(sku);
        if (row == null) {
            throw new IllegalArgumentException("unknown sku " + sku);
        }
        Map<String, String> names = new HashMap<>(row.names());
        names.put(locale, name);
        rows.put(sku, new Row(row.priceCents(), Map.copyOf(names)));
    }

    public Optional<Product> find(String sku, String locale) {
        reads++;
        Row row = rows.get(sku);
        if (row == null) {
            return Optional.empty();
        }
        String name = row.names().getOrDefault(locale, row.names().getOrDefault("en", sku));
        return Optional.of(new Product(sku, locale, name, row.priceCents()));
    }

    public int reads() {
        return reads;
    }
}
