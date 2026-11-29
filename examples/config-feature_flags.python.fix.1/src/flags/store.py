from dataclasses import dataclass


@dataclass(frozen=True)
class Flag:
    name: str
    enabled: bool = True
    percent: int = 100
    allow_users: frozenset = frozenset()


def parse_flags(raw):
    """Build Flag objects from a plain config dict: {name: {enabled, percent, allow_users}}."""
    flags = {}
    for name, spec in raw.items():
        percent = spec.get("percent", 100)
        if isinstance(percent, bool) or not isinstance(percent, int) or not 0 <= percent <= 100:
            raise ValueError(f"flag {name}: percent must be an integer between 0 and 100")
        flags[name] = Flag(
            name=name,
            enabled=spec.get("enabled", True),
            percent=percent,
            allow_users=frozenset(spec.get("allow_users", ())),
        )
    return flags
