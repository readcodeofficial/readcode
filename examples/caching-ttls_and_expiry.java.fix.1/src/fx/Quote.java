package fx;

import java.math.BigDecimal;
import java.time.Instant;

public record Quote(String pair, BigDecimal rate, Instant fetchedAt) {}
