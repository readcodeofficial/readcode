package claims;

public class Claim {

    public enum Status { SUBMITTED, APPROVED, REJECTED }

    private final String id;
    private final String policyHolder;
    private final long amountCents;
    private Status status = Status.SUBMITTED;

    public Claim(String id, String policyHolder, long amountCents) {
        this.id = id;
        this.policyHolder = policyHolder;
        this.amountCents = amountCents;
    }

    public String id() { return id; }

    public String policyHolder() { return policyHolder; }

    public long amountCents() { return amountCents; }

    public Status status() { return status; }

    public void setStatus(Status status) { this.status = status; }
}
