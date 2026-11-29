from feed.cursor import decode_cursor, encode_cursor


class EventRepo:
    def __init__(self, conn):
        self.conn = conn

    def add(self, actor, action):
        cur = self.conn.execute(
            "INSERT INTO events (actor, action) VALUES (?, ?)", (actor, action)
        )
        self.conn.commit()
        return cur.lastrowid

    def remove(self, event_id):
        self.conn.execute("DELETE FROM events WHERE id = ?", (event_id,))
        self.conn.commit()

    def page(self, cursor, limit):
        offset = decode_cursor(cursor) or 0
        rows = self.conn.execute(
            "SELECT id, actor, action FROM events ORDER BY id DESC LIMIT ? OFFSET ?",
            (limit + 1, offset),
        ).fetchall()
        has_more = len(rows) > limit
        items = [dict(r) for r in rows[:limit]]
        next_cursor = encode_cursor(offset + limit) if has_more else None
        return items, next_cursor
