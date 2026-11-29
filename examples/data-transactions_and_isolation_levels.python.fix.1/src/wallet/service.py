from wallet.ledger import Ledger


class WalletService:
    def __init__(self, conn):
        self.ledger = Ledger(conn)

    def pay(self, payer, payee, cents):
        if cents <= 0:
            return "amount must be positive"
        result = self.ledger.transfer(payer, payee, cents)
        return "ok" if result.ok else f"failed: {result.error}"

    def top_up(self, account_id, cents):
        self.ledger.deposit(account_id, cents)

    def summary(self, account_ids):
        return {a: self.ledger.balance(a) for a in account_ids}
