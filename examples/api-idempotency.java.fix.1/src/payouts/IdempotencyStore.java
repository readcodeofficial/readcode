package payouts;

import java.util.HashMap;
import java.util.Map;

public final class IdempotencyStore {
    public record Entry(String fingerprint, PayoutResponse response) {}

    private final Map<String, Entry> entries = new HashMap<>();

    public Entry find(String key) {
        return entries.get(key);
    }

    public void save(String key, String fingerprint, PayoutResponse response) {
        entries.put(key, new Entry(fingerprint, response));
    }

    public int size() {
        return entries.size();
    }
}
