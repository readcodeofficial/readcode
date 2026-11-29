import sqlite3
from dataclasses import dataclass

from wallet.errors import InsufficientFunds, UnknownAccount, WalletError


@dataclass
class TransferResult:
    ok: bool
    error: str = ""


class Ledger:
    def __init__(self, conn):
        self.conn = conn

    def balance(self, account_id):
        row = self.conn.execute(
            "SELECT balance_cents FROM accounts WHERE id = ?", (account_id,)
        ).fetchone()
        if row is None:
            raise UnknownAccount(account_id)
        return row["balance_cents"]

    def deposit(self, account_id, cents):
        cur = self.conn.execute(
            "UPDATE accounts SET balance_cents = balance_cents + ? WHERE id = ?",
            (cents, account_id),
        )
        if cur.rowcount == 0:
            raise UnknownAccount(account_id)
        self.conn.commit()

    def transfer(self, src, dst, cents):
        try:
            cur = self.conn.execute(
                "UPDATE accounts SET balance_cents = balance_cents - ? WHERE id = ?",
                (cents, src),
            )
            if cur.rowcount == 0:
                raise UnknownAccount(src)
            cur = self.conn.execute(
                "UPDATE accounts SET balance_cents = balance_cents + ? WHERE id = ?",
                (cents, dst),
            )
            if cur.rowcount == 0:
                raise UnknownAccount(dst)
            self.conn.execute(
                "INSERT INTO transfers (src, dst, cents) VALUES (?, ?, ?)",
                (src, dst, cents),
            )
            self.conn.commit()
            return TransferResult(True)
        except sqlite3.IntegrityError:
            return TransferResult(False, str(InsufficientFunds(src)))
        except WalletError as exc:
            return TransferResult(False, str(exc))
