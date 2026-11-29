from mailer.settings import load_settings


def batches(items, size):
    for start in range(0, len(items), size):
        yield items[start:start + size]


def send_campaign(env, server, subject, recipients):
    """Send one message per recipient, opening one SMTP session per batch."""
    settings = load_settings(env)
    sent = 0
    for batch in batches(list(recipients), settings.max_batch):
        session = server.connect(
            settings.host,
            settings.port,
            settings.use_tls,
            settings.verify_certs,
            settings.timeout_seconds,
        )
        try:
            for recipient in batch:
                session.send(settings.sender, recipient, subject)
                sent += 1
        finally:
            session.close()
    return sent
