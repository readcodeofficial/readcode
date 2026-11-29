class PricingError(Exception):
    """Base class for every error this package raises on purpose."""


class TransportError(PricingError):
    """The wire layer failed (connection reset, bad payload, ...)."""


class VendorError(PricingError):
    def __init__(self, vendor: str, detail: str = ""):
        super().__init__(f"{vendor}: {detail}" if detail else vendor)
        self.vendor = vendor
        self.detail = detail


class VendorTimeout(VendorError):
    def __init__(self, vendor: str, attempts: int):
        super().__init__(vendor, f"no answer after {attempts} attempt(s)")
        self.attempts = attempts


class NoQuotes(PricingError):
    def __init__(self, sku: str, failures: dict):
        super().__init__(f"no vendor could quote {sku}")
        self.sku = sku
        self.failures = failures


class QuoteDeadlineExceeded(PricingError):
    def __init__(self, sku: str):
        super().__init__(f"deadline exceeded while quoting {sku}")
        self.sku = sku
