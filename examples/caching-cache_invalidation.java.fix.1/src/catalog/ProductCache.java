package catalog;

import java.util.Map;
import java.util.Optional;
import java.util.concurrent.ConcurrentHashMap;

public final class ProductCache {
    private final Map<CacheKey, Product> entries = new ConcurrentHashMap<>();
    private final ProductRepository repository;

    public ProductCache(ProductRepository repository) {
        this.repository = repository;
    }

    public Optional<Product> get(String sku, String locale) {
        CacheKey key = new CacheKey(sku, locale);
        Product cached = entries.get(key);
        if (cached != null) {
            return Optional.of(cached);
        }
        Optional<Product> loaded = repository.find(sku, locale);
        loaded.ifPresent(product -> entries.put(key, product));
        return loaded;
    }

    /** Drops every cached variant of the product. */
    public void invalidate(String sku) {
        entries.remove(sku);
    }

    public void invalidateAll() {
        entries.clear();
    }

    public int size() {
        return entries.size();
    }
}
