from ticketing.errors import SoldOut


class Inventory:
    def __init__(self, capacity):
        self._left = dict(capacity)

    def remaining(self, event_id):
        return self._left.get(event_id, 0)

    def reserve(self, event_id, quantity):
        if self.remaining(event_id) < quantity:
            raise SoldOut(event_id)
        self._left[event_id] = self.remaining(event_id) - quantity
