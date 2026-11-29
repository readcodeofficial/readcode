class TlsHandshakeError(Exception):
    pass


class FakeSmtpServer:
    """In-memory relay. Accepts plaintext only when it was built with supports_tls=False."""

    def __init__(self, supports_tls=True):
        self.supports_tls = supports_tls
        self.connections = []
        self.delivered = []

    def connect(self, host, port, use_tls, verify_certs, timeout):
        if use_tls and not self.supports_tls:
            raise TlsHandshakeError(f"{host}:{port} does not speak TLS")
        self.connections.append(
            {"host": host, "port": port, "use_tls": use_tls, "verify_certs": verify_certs, "timeout": timeout}
        )
        return Session(self)


class Session:
    def __init__(self, server):
        self._server = server

    def send(self, sender, recipient, subject):
        self._server.delivered.append((sender, recipient, subject))

    def close(self):
        pass
