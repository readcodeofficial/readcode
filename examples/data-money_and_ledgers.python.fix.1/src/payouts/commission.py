from decimal import Decimal

from payouts.money import percent_of, to_money

RATES = {
    "standard": Decimal("10"),
    "pro": Decimal("7.5"),
}


def order_total(order):
    return sum((to_money(line.unit_price) * line.quantity for line in order.lines), Decimal("0.00"))


def commission_for(order):
    try:
        rate = RATES[order.tier]
    except KeyError:
        raise ValueError(f"unknown seller tier: {order.tier}") from None
    return percent_of(order_total(order), rate)
