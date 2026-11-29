package invoicing;

import java.util.HashMap;
import java.util.Map;

public class InMemoryTaxRateSource implements TaxRateSource {

    private final Map<String, Map<String, Integer>> tables = new HashMap<>();
    private final Map<String, Integer> loads = new HashMap<>();

    public InMemoryTaxRateSource with(String region, Map<String, Integer> table) {
        tables.put(region, table);
        return this;
    }

    @Override
    public Map<String, Integer> ratesFor(String region) {
        loads.merge(region, 1, Integer::sum);
        Map<String, Integer> table = tables.get(region);
        if (table == null) {
            throw new IllegalArgumentException("unknown region " + region);
        }
        return new HashMap<>(table);
    }

    public int loads(String region) {
        return loads.getOrDefault(region, 0);
    }

    public int totalLoads() {
        return loads.values().stream().mapToInt(Integer::intValue).sum();
    }
}
