package claims;

import java.util.NoSuchElementException;
import java.util.Optional;

public class ClaimController {

    public record Response(int status, String body) {}

    private final ClaimService service;
    private final ClaimRepository repository;

    public ClaimController(ClaimService service, ClaimRepository repository) {
        this.service = service;
        this.repository = repository;
    }

    public Response get(String claimId) {
        Optional<Claim> found = repository.find(claimId);
        if (found.isEmpty()) {
            return new Response(404, "no claim " + claimId);
        }
        Claim claim = found.get();
        return new Response(200, claim.id() + ":" + claim.status());
    }

    public Response approve(String claimId, long adjusterLimitCents) {
        Optional<Claim> found = repository.find(claimId);
        if (found.isEmpty()) {
            return new Response(404, "no claim " + claimId);
        }
        Claim claim = found.get();
        if (claim.status() != Claim.Status.SUBMITTED) {
            return new Response(409, "claim " + claimId + " is already " + claim.status());
        }
        claim.setStatus(Claim.Status.APPROVED);
        repository.save(claim);
        return new Response(200, claim.id() + ":" + claim.status());
    }

    public Response reject(String claimId, String reason) {
        try {
            Claim claim = service.reject(claimId, reason);
            return new Response(200, claim.id() + ":" + claim.status());
        } catch (RuntimeException e) {
            return error(e);
        }
    }

    private Response error(RuntimeException e) {
        if (e instanceof NoSuchElementException) {
            return new Response(404, e.getMessage());
        }
        if (e instanceof IllegalStateException) {
            return new Response(409, e.getMessage());
        }
        if (e instanceof ClaimService.LimitExceededException) {
            return new Response(403, e.getMessage());
        }
        throw e;
    }
}
