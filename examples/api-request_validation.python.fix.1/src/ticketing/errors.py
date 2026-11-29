class ValidationError(Exception):
    def __init__(self, errors):
        super().__init__("; ".join(f"{name}: {message}" for name, message in sorted(errors.items())))
        self.errors = dict(errors)


class SoldOut(Exception):
    def __init__(self, event_id):
        super().__init__(f"event {event_id} cannot fit this order")
        self.event_id = event_id
