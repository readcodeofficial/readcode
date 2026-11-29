package fx;

import java.math.BigDecimal;
import java.math.RoundingMode;

public final class ConversionService {
    private final RateCache rates;

    public ConversionService(RateCache rates) {
        this.rates = rates;
    }

    /** Converts an amount in minor units (cents) from one currency to another. */
    public long convert(long amountCents, String from, String to) {
        if (amountCents < 0) {
            throw new IllegalArgumentException("amount must not be negative");
        }
        if (from.equals(to)) {
            return amountCents;
        }
        Quote quote = rates.get(from + "/" + to);
        return BigDecimal.valueOf(amountCents)
                .multiply(quote.rate())
                .setScale(0, RoundingMode.HALF_EVEN)
                .longValueExact();
    }
}
