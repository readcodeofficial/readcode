package claims;

import java.util.HashMap;
import java.util.Map;
import java.util.Optional;

public class InMemoryClaimRepository implements ClaimRepository {

    private final Map<String, Claim> rows = new HashMap<>();

    @Override
    public Optional<Claim> find(String id) {
        return Optional.ofNullable(rows.get(id));
    }

    @Override
    public void save(Claim claim) {
        rows.put(claim.id(), claim);
    }
}
