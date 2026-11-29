from dataclasses import dataclass
from functools import partial

from .client import VendorClient
from .errors import NoQuotes, PricingError
from .limiter import Limiter
from .models import Quote


@dataclass
class VendorHealth:
    successes: int = 0
    failures: int = 0
    consecutive_failures: int = 0

    def record_success(self) -> None:
        self.successes += 1
        self.consecutive_failures = 0

    def record_failure(self) -> None:
        self.failures += 1
        self.consecutive_failures += 1


class Aggregator:
    """Asks every vendor for a SKU and keeps the cheapest answer."""

    def __init__(self, client: VendorClient, limiter: Limiter, vendors: list[str]):
        self._client = client
        self._limiter = limiter
        self._vendors = list(vendors)
        self.health: dict[str, VendorHealth] = {v: VendorHealth() for v in vendors}

    async def collect(self, sku: str) -> tuple[list[Quote], dict[str, PricingError]]:
        factories = [partial(self._client.fetch_quote, vendor, sku) for vendor in self._vendors]
        results = await self._limiter.map_settled(factories)
        quotes: list[Quote] = []
        failures: dict[str, PricingError] = {}
        for vendor, result in zip(self._vendors, results):
            if isinstance(result, Quote):
                quotes.append(result)
                self.health[vendor].record_success()
            elif isinstance(result, PricingError):
                failures[vendor] = result
                self.health[vendor].record_failure()
            else:
                raise result
        return quotes, failures

    async def best_quote(self, sku: str) -> Quote:
        quotes, failures = await self.collect(sku)
        if not quotes:
            raise NoQuotes(sku, failures)
        return min(quotes, key=lambda q: (q.price_cents, q.vendor))
