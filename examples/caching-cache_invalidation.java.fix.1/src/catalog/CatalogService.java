package catalog;

import java.util.NoSuchElementException;

public final class CatalogService {
    private final ProductRepository repository;
    private final ProductCache cache;

    public CatalogService(ProductRepository repository, ProductCache cache) {
        this.repository = repository;
        this.cache = cache;
    }

    public Product product(String sku, String locale) {
        return cache.get(sku, locale).orElseThrow(() -> new NoSuchElementException("unknown sku " + sku));
    }

    public void changePrice(String sku, long newPriceCents) {
        if (newPriceCents <= 0) {
            throw new IllegalArgumentException("price must be positive");
        }
        repository.updatePrice(sku, newPriceCents);
        cache.invalidate(sku);
    }

    public void rename(String sku, String locale, String name) {
        repository.updateName(sku, locale, name);
        cache.invalidate(sku);
    }
}
