from feed.repo import EventRepo

MAX_LIMIT = 50


class ActivityFeed:
    def __init__(self, conn):
        self.repo = EventRepo(conn)

    def record(self, actor, action):
        return self.repo.add(actor, action)

    def page(self, cursor=None, limit=20):
        limit = max(1, min(int(limit), MAX_LIMIT))
        items, next_cursor = self.repo.page(cursor, limit)
        return {"items": items, "next_cursor": next_cursor}

    def walk(self, limit=20):
        """Yield every event, newest first, by following next_cursor."""
        cursor = None
        while True:
            result = self.page(cursor, limit)
            yield from result["items"]
            cursor = result["next_cursor"]
            if cursor is None:
                return

    def by_actor(self, actor, limit=20):
        """Newest events of one actor, taken from the first pages of the feed."""
        found = []
        for event in self.walk(limit=MAX_LIMIT):
            if event["actor"] == actor:
                found.append(event)
                if len(found) == limit:
                    break
        return found
