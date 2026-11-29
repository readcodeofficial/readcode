from dataclasses import dataclass, field
from datetime import date, timedelta

from dunning.reminders import MailerError


@dataclass
class RecordingMailer:
    """In-memory mailer that records what it was asked to send."""

    sent = []
    fail_for: set = field(default_factory=set)

    def send(self, to, subject, body):
        if to in self.fail_for:
            raise MailerError(f"mailbox unavailable for {to}")
        self.sent.append((to, subject, body))

    def recipients(self):
        return [to for to, _, _ in self.sent]


@dataclass
class FakeClock:
    current: date = date(2025, 3, 1)

    def today(self):
        return self.current

    def advance(self, days):
        self.current = self.current + timedelta(days=days)
