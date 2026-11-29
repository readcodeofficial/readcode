package loyalty;

import java.util.Map;
import java.util.NoSuchElementException;
import java.util.concurrent.ConcurrentHashMap;

public final class LoyaltyService {
    private final AccountStore store;
    private final Map<String, LoyaltyAccount> cache = new ConcurrentHashMap<>();

    public LoyaltyService(AccountStore store) {
        this.store = store;
    }

    public LoyaltyAccount get(String id) {
        LoyaltyAccount cached = cache.get(id);
        if (cached != null) {
            return cached;
        }
        LoyaltyAccount loaded = store.load(id);
        if (loaded == null) {
            throw new NoSuchElementException("no loyalty account " + id);
        }
        cache.put(id, loaded);
        return loaded;
    }

    public LoyaltyAccount earn(String id, int points) {
        if (points <= 0) {
            throw new IllegalArgumentException("points must be positive");
        }
        LoyaltyAccount current = get(id);
        int total = current.points() + points;
        LoyaltyAccount updated = new LoyaltyAccount(id, total, tierFor(total));
        cache.put(id, updated);
        store.save(updated);
        return updated;
    }

    public LoyaltyAccount redeem(String id, int points) {
        LoyaltyAccount current = get(id);
        if (points <= 0 || points > current.points()) {
            throw new IllegalArgumentException("cannot redeem " + points + " of " + current.points() + " points");
        }
        int total = current.points() - points;
        LoyaltyAccount updated = new LoyaltyAccount(id, total, tierFor(total));
        store.save(updated);
        cache.put(id, updated);
        return updated;
    }

    static String tierFor(int points) {
        if (points >= 5_000) {
            return "GOLD";
        }
        if (points >= 1_000) {
            return "SILVER";
        }
        return "BASIC";
    }
}
