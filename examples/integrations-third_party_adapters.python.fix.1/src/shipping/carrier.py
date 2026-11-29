class CarrierError(Exception):
    pass


class FakeCarrierClient:
    """Stands in for the carrier's HTTP API. Returns the JSON body it was constructed with."""

    def __init__(self, body=None, fail=False):
        self.body = body if body is not None else {"rates": []}
        self.fail = fail
        self.requests = []

    def quote(self, weight_grams, destination_zip):
        self.requests.append((weight_grams, destination_zip))
        if self.fail:
            raise CarrierError("carrier unavailable")
        return self.body
