import asyncio
from collections.abc import Awaitable, Callable
from typing import Any


class Limiter:
    """Caps how many vendor calls are in flight at once across the whole service."""

    def __init__(self, limit: int):
        if limit < 1:
            raise ValueError("limit must be at least 1")
        self._sem = asyncio.Semaphore(limit)
        self.limit = limit
        self.active = 0
        self.peak = 0
        self.completed = 0

    async def run(self, factory: Callable[[], Awaitable[Any]]) -> Any:
        async with self._sem:
            self.active += 1
            self.peak = max(self.peak, self.active)
            try:
                return await factory()
            finally:
                self.active -= 1
                self.completed += 1

    async def map_settled(self, factories: list[Callable[[], Awaitable[Any]]]) -> list[Any]:
        """Run every factory under the limit; failures come back as values, in order."""
        return await asyncio.gather(
            *(self.run(factory) for factory in factories),
            return_exceptions=True,
        )
