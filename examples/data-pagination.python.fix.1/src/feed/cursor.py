import base64


class BadCursor(ValueError):
    pass


def encode_cursor(value):
    return base64.urlsafe_b64encode(str(int(value)).encode()).decode().rstrip("=")


def decode_cursor(token):
    if token is None:
        return None
    try:
        padded = token + "=" * (-len(token) % 4)
        value = int(base64.urlsafe_b64decode(padded.encode()).decode())
    except (ValueError, UnicodeDecodeError):
        raise BadCursor(f"invalid cursor {token!r}") from None
    if value < 0:
        raise BadCursor(f"invalid cursor {token!r}")
    return value
