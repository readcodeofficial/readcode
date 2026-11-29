from dataclasses import dataclass, field
from decimal import Decimal


@dataclass(frozen=True)
class OrderLine:
    sku: str
    unit_price: Decimal
    quantity: int = 1


@dataclass
class Order:
    id: str
    seller_id: str
    tier: str
    lines: list = field(default_factory=list)
