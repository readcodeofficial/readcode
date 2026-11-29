package loyalty;

import java.util.HashMap;
import java.util.Map;

/** In-memory stand-in for the accounts table. */
public final class AccountStore {
    private final Map<String, LoyaltyAccount> rows = new HashMap<>();
    private boolean available = true;
    private int loads;

    public void setAvailable(boolean available) {
        this.available = available;
    }

    public LoyaltyAccount load(String id) {
        requireAvailable();
        loads++;
        return rows.get(id);
    }

    public void save(LoyaltyAccount account) {
        requireAvailable();
        rows.put(account.id(), account);
    }

    /** Test and seeding helper that bypasses the availability switch. */
    public void seed(LoyaltyAccount account) {
        rows.put(account.id(), account);
    }

    public LoyaltyAccount peek(String id) {
        return rows.get(id);
    }

    public int loads() {
        return loads;
    }

    private void requireAvailable() {
        if (!available) {
            throw new StoreUnavailableException("accounts database is unavailable");
        }
    }
}
