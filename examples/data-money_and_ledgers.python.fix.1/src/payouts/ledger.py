from decimal import Decimal

from payouts.commission import commission_for, order_total
from payouts.money import format_money

FUNDS = "customer_funds"
FEES = "platform_fees"


class Ledger:
    def __init__(self):
        self.entries = []
        self._sales = {}

    def _post(self, order_id, account, debit, credit):
        self.entries.append({"order": order_id, "account": account, "debit": debit, "credit": credit})

    def post_sale(self, order):
        if order.id in self._sales:
            raise ValueError(f"order {order.id} already posted")
        gross = order_total(order)
        fee = commission_for(order)
        payout = gross - fee
        self._sales[order.id] = (order.seller_id, gross, fee, payout)
        self._post(order.id, FUNDS, gross, Decimal("0.00"))
        self._post(order.id, FEES, Decimal("0.00"), fee)
        self._post(order.id, f"seller:{order.seller_id}", Decimal("0.00"), payout)

    def post_refund(self, order_id):
        seller_id, gross, fee, payout = self._sales.pop(order_id)
        self._post(order_id, FUNDS, Decimal("0.00"), gross)
        self._post(order_id, FEES, fee, Decimal("0.00"))
        self._post(order_id, f"seller:{seller_id}", payout, Decimal("0.00"))

    def balance(self, account):
        """Credit minus debit for an account."""
        return sum((e["credit"] - e["debit"] for e in self.entries if e["account"] == account), Decimal("0.00"))

    def is_balanced(self):
        debits = sum((e["debit"] for e in self.entries), Decimal("0.00"))
        credits = sum((e["credit"] for e in self.entries), Decimal("0.00"))
        return debits == credits

    def statement(self, seller_id):
        account = f"seller:{seller_id}"
        lines = [f"{e['order']:<8} {format_money(e['credit'] - e['debit']):>10}" for e in self.entries if e["account"] == account]
        lines.append(f"{'total':<8} {format_money(self.balance(account)):>10}")
        return "\n".join(lines)
