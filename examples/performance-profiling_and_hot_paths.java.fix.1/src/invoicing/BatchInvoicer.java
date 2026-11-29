package invoicing;

import java.util.List;
import java.util.Map;

public class BatchInvoicer {

    private final TaxRateSource source;

    public BatchInvoicer(TaxRateSource source) {
        this.source = source;
    }

    public InvoiceTotal priceBatch(List<LineItem> lines) {
        long net = 0;
        long tax = 0;
        for (LineItem line : lines) {
            Map<String, Integer> rates = source.ratesFor(line.region());
            Integer basisPoints = rates.get(line.category());
            if (basisPoints == null) {
                throw new IllegalArgumentException(
                        "no tax rate for category " + line.category() + " in " + line.region());
            }
            net += line.netCents();
            tax += (line.netCents() * basisPoints + 5_000) / 10_000;
        }
        return new InvoiceTotal(net, tax);
    }
}
