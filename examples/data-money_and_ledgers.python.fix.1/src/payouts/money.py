from decimal import Decimal

CENT = Decimal("0.01")
HUNDRED = Decimal(100)


def to_money(value):
    """Normalise a number or numeric string to a Decimal with exactly two places."""
    return Decimal(str(value)).quantize(CENT)


def percent_of(amount, rate_percent):
    return to_money(Decimal(amount) * Decimal(rate_percent) / HUNDRED)


def format_money(amount):
    sign = "-" if amount < 0 else ""
    return f"{sign}${abs(amount):,.2f}"
