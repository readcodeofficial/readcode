import asyncio

from .errors import TransportError, VendorError, VendorTimeout
from .models import Quote, Transport


class VendorClient:
    """Fetches one quote from one vendor, with a per-attempt timeout and retries."""

    def __init__(
        self,
        transport: Transport,
        attempt_timeout: float = 0.5,
        retries: int = 2,
        backoff: float = 0.001,
    ):
        self._transport = transport
        self._attempt_timeout = attempt_timeout
        self._retries = retries
        self._backoff = backoff
        self.attempts: dict[str, int] = {}

    async def fetch_quote(self, vendor: str, sku: str) -> Quote:
        for attempt in range(self._retries + 1):
            self.attempts[vendor] = self.attempts.get(vendor, 0) + 1
            try:
                async with asyncio.timeout(self._attempt_timeout):
                    quote = await self._transport.quote(vendor, sku)
            except (asyncio.TimeoutError, asyncio.CancelledError):
                if attempt < self._retries:
                    await asyncio.sleep(self._backoff * (2**attempt))
                continue
            except TransportError as exc:
                raise VendorError(vendor, str(exc)) from exc
            return self._validate(vendor, sku, quote)
        raise VendorTimeout(vendor, self._retries + 1)

    @staticmethod
    def _validate(vendor: str, sku: str, quote: Quote) -> Quote:
        if quote.sku != sku:
            raise VendorError(vendor, f"answered for {quote.sku}, asked for {sku}")
        if quote.price_cents <= 0:
            raise VendorError(vendor, "non-positive price")
        return quote
