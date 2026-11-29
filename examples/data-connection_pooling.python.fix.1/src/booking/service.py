from booking import repo
from booking.pool import PoolTimeout
from booking.repo import SeatTaken


class BoxOffice:
    def __init__(self, pool):
        self.pool = pool

    def book(self, seat, who):
        try:
            with self.pool.connection() as conn:
                repo.reserve(conn, seat, who)
                conn.commit()
            return f"{who} booked {seat}"
        except SeatTaken as exc:
            return f"sorry, {exc}"
        except PoolTimeout:
            return "box office busy, try again"

    def who_has(self, seat):
        with self.pool.connection() as conn:
            return repo.holder_of(conn, seat)

    def attempts(self):
        with self.pool.connection() as conn:
            return repo.attempt_count(conn)
