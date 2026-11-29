package claims;

import java.util.Optional;

public interface ClaimRepository {

    Optional<Claim> find(String id);

    void save(Claim claim);
}
