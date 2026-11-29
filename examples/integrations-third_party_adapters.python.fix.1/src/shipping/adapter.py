from shipping.models import Rate

DEFAULT_ETA_DAYS = 7


def parse_rate(raw):
    base = raw["base_cents"]
    surcharge = raw.get("surcharge_cents", 0)
    eta_days = raw.get("eta_days", DEFAULT_ETA_DAYS)
    return Rate(service=raw["service"], price_cents=base + surcharge, eta_days=eta_days)


def fetch_rates(client, parcel):
    body = client.quote(parcel.weight_grams, parcel.destination_zip)
    rates = []
    for raw in body.get("rates", []):
        if raw.get("available", True) is False:
            continue
        rates.append(parse_rate(raw))
    return rates
