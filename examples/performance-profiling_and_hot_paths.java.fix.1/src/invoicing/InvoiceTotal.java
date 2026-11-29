package invoicing;

public record InvoiceTotal(long netCents, long taxCents) {

    public long grossCents() {
        return netCents + taxCents;
    }
}
