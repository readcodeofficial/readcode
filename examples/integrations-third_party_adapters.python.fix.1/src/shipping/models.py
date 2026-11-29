from dataclasses import dataclass


@dataclass(frozen=True)
class Parcel:
    weight_grams: int
    destination_zip: str


@dataclass(frozen=True)
class Rate:
    service: str
    price_cents: int
    eta_days: int

    def label(self):
        return f"{self.service}: ${self.price_cents // 100}.{self.price_cents % 100:02d}, {self.eta_days} days"
