from dataclasses import dataclass

from quantumoak.blockchain.policy import MAX_SUPPLY
from quantumoak.blockchain.transaction import Transaction
from quantumoak.wallet.core import valid_address


@dataclass(frozen=True)
class Account:
    balance: int = 0
    nonce: int = 0


class Ledger:
    def __init__(self, allocations=None):
        self._accounts = {}
        self._fees = 0

        allocations = allocations or {}

        for address, amount in allocations.items():
            if not valid_address(address):
                raise ValueError("Invalid genesis address")

            if type(amount) is not int or amount < 0:
                raise ValueError("Invalid genesis amount")

            self._accounts[address] = Account(amount)

        if self.total_supply > MAX_SUPPLY:
            raise ValueError("Supply cap exceeded")

    def account(self, address):
        return self._accounts.get(address, Account())

    def balance(self, address):
        return self.account(address).balance

    def nonce(self, address):
        return self.account(address).nonce

    @property
    def fees(self):
        return self._fees

    @property
    def total_supply(self):
        return (
            sum(a.balance for a in self._accounts.values())
            + self._fees
        )

    def apply(self, tx: Transaction):
        if not isinstance(tx, Transaction):
            raise ValueError("Invalid transaction type")

        if not tx.valid():
            raise ValueError("Invalid transaction")

        sender = self.account(tx.sender)
        recipient = self.account(tx.recipient)

        if tx.nonce != sender.nonce:
            raise ValueError("Invalid nonce")

        cost = tx.amount + tx.fee

        if sender.balance < cost:
            raise ValueError("Insufficient balance")

        self._accounts[tx.sender] = Account(
            balance=sender.balance - cost,
            nonce=sender.nonce + 1,
        )

        self._accounts[tx.recipient] = Account(
            balance=recipient.balance + tx.amount,
            nonce=recipient.nonce,
        )

        self._fees += tx.fee

        return tx.txid
