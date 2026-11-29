import queue
from contextlib import contextmanager


class PoolTimeout(Exception):
    pass


class ConnectionPool:
    def __init__(self, factory, size, timeout=0.05):
        self.size = size
        self.timeout = timeout
        self._idle = queue.Queue()
        for _ in range(size):
            self._idle.put(factory())

    @contextmanager
    def connection(self):
        try:
            conn = self._idle.get(timeout=self.timeout)
        except queue.Empty:
            raise PoolTimeout(f"no free connection after {self.timeout}s") from None
        yield conn
        conn.rollback()
        self._idle.put(conn)

    def idle_count(self):
        return self._idle.qsize()

    def close(self):
        while not self._idle.empty():
            self._idle.get_nowait().close()
