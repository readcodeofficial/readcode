from ticketing.errors import SoldOut, ValidationError
from ticketing.validation import validate_order

PRICE_CENTS = {"floor": 4500, "balcony": 3000, "vip": 12000}


def create_order(payload, inventory):
    try:
        order = validate_order(payload)
    except ValidationError as exc:
        return 400, {"errors": exc.errors}
    try:
        inventory.reserve(order["event_id"], order["quantity"])
    except SoldOut:
        return 409, {"error": "sold_out"}
    total = PRICE_CENTS[order["section"]] * order["quantity"]
    return 201, {"order": order, "total_cents": total}
