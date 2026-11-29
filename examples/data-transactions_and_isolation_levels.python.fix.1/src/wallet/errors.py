class WalletError(Exception):
    pass


class UnknownAccount(WalletError):
    def __init__(self, account_id):
        super().__init__(f"unknown account {account_id}")
        self.account_id = account_id


class InsufficientFunds(WalletError):
    def __init__(self, account_id):
        super().__init__(f"insufficient funds in account {account_id}")
        self.account_id = account_id
