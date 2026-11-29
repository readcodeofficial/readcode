import asyncio

from .models import AuditRecord, AuditSink


class AuditFlusher:
    """Buffers audit records and writes them to the sink in the background."""

    def __init__(self, sink: AuditSink, interval: float = 0.05, batch_size: int = 20):
        self._sink = sink
        self._interval = interval
        self._batch_size = batch_size
        self._buffer: list[AuditRecord] = []
        self._wake = asyncio.Event()
        self.flushes = 0
        self.sink_errors = 0

    def record(self, rec: AuditRecord) -> None:
        self._buffer.append(rec)
        if len(self._buffer) >= self._batch_size:
            self._wake.set()

    @property
    def pending(self) -> int:
        return len(self._buffer)

    async def run(self) -> None:
        try:
            while True:
                try:
                    await asyncio.wait_for(self._wake.wait(), self._interval)
                except TimeoutError:
                    pass
                self._wake.clear()
                await self.flush()
        except asyncio.CancelledError:
            await self.flush()
            raise

    async def flush(self) -> None:
        if not self._buffer:
            return
        batch, self._buffer = self._buffer, []
        try:
            await self._sink.write(batch)
        except Exception:
            self.sink_errors += 1
            self._buffer = batch + self._buffer
            return
        self.flushes += 1
