package claims;

import java.util.NoSuchElementException;

public class ClaimService {

    public static class LimitExceededException extends RuntimeException {
        public LimitExceededException(String message) {
            super(message);
        }
    }

    public interface Notifier {
        void send(String recipient, String message);
    }

    private final ClaimRepository repository;
    private final Notifier notifier;

    public ClaimService(ClaimRepository repository, Notifier notifier) {
        this.repository = repository;
        this.notifier = notifier;
    }

    public Claim approve(String claimId, long adjusterLimitCents) {
        Claim claim = load(claimId);
        if (claim.amountCents() > adjusterLimitCents) {
            throw new LimitExceededException("claim " + claimId + " exceeds the adjuster limit");
        }
        claim.setStatus(Claim.Status.APPROVED);
        repository.save(claim);
        notifier.send(claim.policyHolder(), "Claim " + claimId + " was approved for " + claim.amountCents() + " cents");
        return claim;
    }

    public Claim reject(String claimId, String reason) {
        Claim claim = load(claimId);
        claim.setStatus(Claim.Status.REJECTED);
        repository.save(claim);
        notifier.send(claim.policyHolder(), "Claim " + claimId + " was rejected: " + reason);
        return claim;
    }

    private Claim load(String claimId) {
        Claim claim = repository.find(claimId)
                .orElseThrow(() -> new NoSuchElementException("no claim " + claimId));
        if (claim.status() != Claim.Status.SUBMITTED) {
            throw new IllegalStateException("claim " + claimId + " is already " + claim.status());
        }
        return claim;
    }
}
