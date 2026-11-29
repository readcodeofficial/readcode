package support;

public record Ticket(String tenantId, long number, String subject, String status) {

    public Ticket withStatus(String newStatus) {
        return new Ticket(tenantId, number, subject, newStatus);
    }
}
