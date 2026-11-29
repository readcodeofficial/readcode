from shipping.adapter import fetch_rates
from shipping.carrier import CarrierError

FREE_SHIPPING_THRESHOLD_CENTS = 7500


def shipping_options(client, parcel, cart_total_cents):
    """Options for the checkout page: sorted by price, with the free tier applied to ground service."""
    try:
        rates = fetch_rates(client, parcel)
    except CarrierError:
        return []
    options = []
    for rate in rates:
        price = rate.price_cents
        if rate.service == "ground" and cart_total_cents >= FREE_SHIPPING_THRESHOLD_CENTS:
            price = 0
        options.append({"service": rate.service, "price_cents": price, "eta_days": rate.eta_days})
    return sorted(options, key=lambda o: (o["price_cents"], o["eta_days"]))


def fastest_option(options):
    return min(options, key=lambda o: o["eta_days"]) if options else None


def cheapest_within(options, max_days):
    """Cheapest option that arrives in at most max_days, or None."""
    eligible = [o for o in options if o["eta_days"] <= max_days]
    return min(eligible, key=lambda o: o["price_cents"]) if eligible else None


def describe(options):
    lines = []
    for option in options:
        price = "free" if option["price_cents"] == 0 else f"${option['price_cents'] / 100:.2f}"
        lines.append(f"{option['service']:<10} {price:>8}  {option['eta_days']} day(s)")
    return "\n".join(lines)


def checkout_summary(client, parcel, cart_total_cents, deadline_days=None):
    options = shipping_options(client, parcel, cart_total_cents)
    summary = {"options": options, "fastest": fastest_option(options)}
    if deadline_days is not None:
        summary["cheapest_in_time"] = cheapest_within(options, deadline_days)
    return summary
