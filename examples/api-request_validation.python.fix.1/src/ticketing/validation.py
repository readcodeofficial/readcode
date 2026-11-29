from ticketing.errors import ValidationError

MAX_PER_ORDER = 8
MAX_HOLD_MINUTES = 30
SECTIONS = ("floor", "balcony", "vip")


def is_integer(value):
    return isinstance(value, int)


def require_int(payload, field, errors, minimum=None, maximum=None, required=True):
    if field not in payload:
        if required:
            errors[field] = "is required"
        return None
    value = payload[field]
    if not is_integer(value):
        errors[field] = "must be an integer"
        return None
    if minimum is not None and value < minimum:
        errors[field] = f"must be at least {minimum}"
        return None
    if maximum is not None and value > maximum:
        errors[field] = f"must be at most {maximum}"
        return None
    return value


def require_str(payload, field, errors, max_length=64):
    value = payload.get(field)
    if value is None:
        errors[field] = "is required"
        return None
    if not isinstance(value, str) or not value.strip():
        errors[field] = "must be a non-empty string"
        return None
    if len(value) > max_length:
        errors[field] = f"must be at most {max_length} characters"
        return None
    return value.strip()


def validate_order(payload):
    errors = {}
    event_id = require_str(payload, "event_id", errors, max_length=32)
    email = require_str(payload, "email", errors, max_length=120)
    if email is not None and "@" not in email:
        errors["email"] = "must be an email address"
    quantity = require_int(payload, "quantity", errors, minimum=1, maximum=MAX_PER_ORDER)
    hold = require_int(payload, "seat_hold_minutes", errors, minimum=0, maximum=MAX_HOLD_MINUTES, required=False)
    section = payload.get("section", "floor")
    if section not in SECTIONS:
        errors["section"] = "must be one of " + ", ".join(SECTIONS)
    if errors:
        raise ValidationError(errors)
    return {
        "event_id": event_id,
        "email": email,
        "quantity": quantity,
        "section": section,
        "seat_hold_minutes": hold or 0,
    }
