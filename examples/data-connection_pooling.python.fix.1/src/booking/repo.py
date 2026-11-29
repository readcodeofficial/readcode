class SeatTaken(Exception):
    def __init__(self, seat, holder):
        super().__init__(f"seat {seat} is already held by {holder}")
        self.seat = seat
        self.holder = holder


def reserve(conn, seat, who):
    conn.execute("INSERT INTO attempts (seat, who) VALUES (?, ?)", (seat, who))
    row = conn.execute("SELECT holder FROM seats WHERE seat = ?", (seat,)).fetchone()
    if row is not None:
        raise SeatTaken(seat, row["holder"])
    conn.execute("INSERT INTO seats (seat, holder) VALUES (?, ?)", (seat, who))


def holder_of(conn, seat):
    row = conn.execute("SELECT holder FROM seats WHERE seat = ?", (seat,)).fetchone()
    return row["holder"] if row else None


def attempt_count(conn):
    return conn.execute("SELECT COUNT(*) FROM attempts").fetchone()[0]
