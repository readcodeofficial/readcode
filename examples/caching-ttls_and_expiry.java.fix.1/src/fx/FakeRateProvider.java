package fx;

import java.math.BigDecimal;
import java.time.Clock;
import java.util.HashMap;
import java.util.Map;

public final class FakeRateProvider implements RateProvider {
    private final Clock clock;
    private final Map<String, BigDecimal> rates = new HashMap<>();
    private int fetches;

    public FakeRateProvider(Clock clock) {
        this.clock = clock;
    }

    public void setRate(String pair, String rate) {
        rates.put(pair, new BigDecimal(rate));
    }

    @Override
    public Quote fetch(String pair) {
        fetches++;
        BigDecimal rate = rates.get(pair);
        if (rate == null) {
            throw new IllegalArgumentException("no such currency pair " + pair);
        }
        return new Quote(pair, rate, clock.instant());
    }

    public int fetches() {
        return fetches;
    }
}
