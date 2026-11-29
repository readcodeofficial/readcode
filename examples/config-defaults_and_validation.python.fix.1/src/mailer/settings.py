from dataclasses import dataclass

MAX_PORT = 65535


class ConfigError(ValueError):
    pass


@dataclass(frozen=True)
class MailSettings:
    host: str
    port: int
    use_tls: bool
    verify_certs: bool
    timeout_seconds: float
    max_batch: int
    sender: str


def read_flag(env, key, default):
    raw = env.get(key)
    if raw is None:
        return default
    return bool(raw)


def read_int(env, key, default, minimum=1, maximum=None):
    raw = env.get(key)
    if raw is None:
        return default
    try:
        value = int(raw)
    except ValueError:
        raise ConfigError(f"{key} must be an integer, got {raw!r}") from None
    if value < minimum or (maximum is not None and value > maximum):
        raise ConfigError(f"{key} is out of range: {value}")
    return value


def load_settings(env):
    host = env.get("MAIL_HOST", "").strip()
    if not host:
        raise ConfigError("MAIL_HOST is required")
    try:
        timeout = float(env.get("MAIL_TIMEOUT", "10"))
    except ValueError:
        raise ConfigError("MAIL_TIMEOUT must be a number") from None
    if timeout <= 0:
        raise ConfigError("MAIL_TIMEOUT must be positive")
    return MailSettings(
        host=host,
        port=read_int(env, "MAIL_PORT", 587, maximum=MAX_PORT),
        use_tls=read_flag(env, "MAIL_USE_TLS", True),
        verify_certs=read_flag(env, "MAIL_VERIFY_CERTS", True),
        timeout_seconds=timeout,
        max_batch=read_int(env, "MAIL_MAX_BATCH", 50, maximum=500),
        sender=env.get("MAIL_SENDER", "news@example.com"),
    )
