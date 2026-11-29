from dataclasses import dataclass
from typing import Protocol


@dataclass(frozen=True)
class Quote:
    vendor: str
    sku: str
    price_cents: int
    currency: str = "USD"


@dataclass(frozen=True)
class AuditRecord:
    sku: str
    outcome: str
    vendor: str | None = None
    detail: str = ""


class Transport(Protocol):
    async def quote(self, vendor: str, sku: str) -> Quote: ...


class AuditSink(Protocol):
    async def write(self, batch: list[AuditRecord]) -> None: ...
