package fx;

import java.time.Clock;
import java.time.Duration;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

public final class RateCache {
    private final RateProvider provider;
    private final Clock clock;
    private final Duration ttl;
    private final Map<String, Quote> quotes = new ConcurrentHashMap<>();
    private int hits;

    public RateCache(RateProvider provider, Clock clock, Duration ttl) {
        this.provider = provider;
        this.clock = clock;
        this.ttl = ttl;
    }

    public Quote get(String pair) {
        Quote cached = quotes.get(pair);
        if (cached != null && isFresh(cached)) {
            hits++;
            return cached;
        }
        Quote fresh = provider.fetch(pair);
        quotes.put(pair, fresh);
        return fresh;
    }

    private boolean isFresh(Quote quote) {
        Duration age = Duration.between(quote.fetchedAt(), clock.instant());
        return age.toSeconds() < ttl.toSeconds();
    }

    public int hits() {
        return hits;
    }
}
