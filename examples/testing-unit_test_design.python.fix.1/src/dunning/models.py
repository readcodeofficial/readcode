from dataclasses import dataclass
from datetime import date


@dataclass
class Invoice:
    id: str
    customer_email: str
    amount_cents: int
    due_date: date
    paid: bool = False
    last_stage: int = 0

    def amount_text(self):
        return f"${self.amount_cents // 100}.{self.amount_cents % 100:02d}"

    def days_overdue(self, today):
        return max((today - self.due_date).days, 0)


def outstanding_cents(invoices):
    return sum(i.amount_cents for i in invoices if not i.paid)
