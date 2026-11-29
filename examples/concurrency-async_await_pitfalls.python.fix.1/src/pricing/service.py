import asyncio
import contextlib
from dataclasses import dataclass, field

from .aggregator import Aggregator
from .client import VendorClient
from .errors import NoQuotes, PricingError, QuoteDeadlineExceeded
from .flusher import AuditFlusher
from .limiter import Limiter
from .models import AuditRecord, AuditSink, Quote, Transport


class PricingService:
    """Public entry point: quote a SKU within a deadline and audit the outcome."""

    def __init__(self, aggregator: Aggregator, flusher: AuditFlusher, deadline: float = 1.0):
        self._aggregator = aggregator
        self._flusher = flusher
        self._deadline = deadline
        self._flush_task: asyncio.Task | None = None

    async def start(self) -> None:
        if self._flush_task is None:
            self._flush_task = asyncio.create_task(self._flusher.run(), name="audit-flusher")

    async def stop(self) -> None:
        task, self._flush_task = self._flush_task, None
        if task is None:
            return
        task.cancel()
        with contextlib.suppress(asyncio.CancelledError):
            await task

    async def quote(self, sku: str) -> Quote:
        try:
            async with asyncio.timeout(self._deadline):
                best = await self._aggregator.best_quote(sku)
        except TimeoutError:
            self._flusher.record(AuditRecord(sku, "deadline"))
            raise QuoteDeadlineExceeded(sku) from None
        except NoQuotes as exc:
            self._flusher.record(AuditRecord(sku, "no_quotes", detail=",".join(sorted(exc.failures))))
            raise
        self._flusher.record(AuditRecord(sku, "ok", vendor=best.vendor))
        return best

    async def quote_many(self, skus: list[str]) -> dict[str, Quote | PricingError]:
        results = await asyncio.gather(*(self.quote(s) for s in skus), return_exceptions=True)
        out: dict[str, Quote | PricingError] = {}
        for sku, result in zip(skus, results):
            if isinstance(result, BaseException) and not isinstance(result, PricingError):
                raise result
            out[sku] = result
        return out

    def status(self) -> dict[str, dict[str, int]]:
        return {
            vendor: {"ok": h.successes, "failed": h.failures, "streak": h.consecutive_failures}
            for vendor, h in self._aggregator.health.items()
        }


@dataclass(frozen=True)
class Settings:
    vendors: list[str] = field(default_factory=list)
    max_in_flight: int = 8
    attempt_timeout: float = 0.5
    retries: int = 2
    deadline: float = 2.0
    flush_interval: float = 0.25
    flush_batch: int = 50

    def validate(self) -> None:
        if not self.vendors:
            raise ValueError("at least one vendor is required")
        if self.max_in_flight < 1:
            raise ValueError("max_in_flight must be at least 1")
        if self.attempt_timeout <= 0 or self.deadline <= 0:
            raise ValueError("timeouts must be positive")
        if self.retries < 0:
            raise ValueError("retries cannot be negative")


def build_service(settings: Settings, transport: Transport, sink: AuditSink) -> PricingService:
    settings.validate()
    client = VendorClient(
        transport,
        attempt_timeout=settings.attempt_timeout,
        retries=settings.retries,
    )
    aggregator = Aggregator(client, Limiter(settings.max_in_flight), settings.vendors)
    flusher = AuditFlusher(sink, interval=settings.flush_interval, batch_size=settings.flush_batch)
    return PricingService(aggregator, flusher, deadline=settings.deadline)
