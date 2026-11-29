STAGE_DAYS = (3, 7, 14)
SUBJECTS = {
    1: "Friendly reminder: invoice {id} is overdue",
    2: "Second notice: invoice {id} is overdue",
    3: "Final notice: invoice {id} is seriously overdue",
}


class MailerError(Exception):
    pass


def stage_for(days_overdue):
    stage = 0
    for index, threshold in enumerate(STAGE_DAYS, start=1):
        if days_overdue >= threshold:
            stage = index
    return stage


def summarize(invoices, failed):
    unpaid = [i for i in invoices if not i.paid]
    return {
        "unpaid": len(unpaid),
        "reminded": sum(1 for i in unpaid if i.last_stage > 0 and i.id not in failed),
        "failed": len(failed),
    }


class ReminderJob:
    def __init__(self, mailer, clock):
        self.mailer = mailer
        self.clock = clock

    def run(self, invoices):
        """Send the next reminder for each overdue, unpaid invoice. Returns ids that failed."""
        failed = []
        today = self.clock.today()
        for invoice in invoices:
            if invoice.paid:
                continue
            stage = stage_for(invoice.days_overdue(today))
            if stage <= invoice.last_stage:
                continue
            subject = SUBJECTS[stage].format(id=invoice.id)
            body = f"Invoice {invoice.id} for {invoice.amount_text()} was due on {invoice.due_date.isoformat()}."
            try:
                self.mailer.send(invoice.customer_email, subject, body)
            except MailerError:
                failed.append(invoice.id)
                continue
            invoice.last_stage = stage
        return failed
