package invoicing;

import java.util.Map;

public interface TaxRateSource {

    /** Loads the full rate table for a region: product category to rate in basis points. Expensive. */
    Map<String, Integer> ratesFor(String region);
}
