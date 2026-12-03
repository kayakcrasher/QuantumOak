from dataclasses import dataclass

from quantumoak.blockchain.policy import MAX_SUPPLY
from quantumoak.blockchain.transaction import Transaction
from quantumoak.wallet.core import valid_address


@dataclass(frozen=True)
class Account:
    balance: int = 0
    nonce: int = 0
    bonded: int = 0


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
            sum(a.balance + a.bonded for a in self._accounts.values())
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
            bonded=sender.bonded,
        )

        self._accounts[tx.recipient] = Account(
            balance=recipient.balance + tx.amount,
            nonce=recipient.nonce,
            bonded=recipient.bonded,
        )

        self._fees += tx.fee

        return tx.txid

    def snapshot(self):
        return {
            "version": 1,
            "fees": self._fees,
            "accounts": {
                address: {
                    "balance": account.balance,
                    "nonce": account.nonce,
                    "bonded": account.bonded,
                }
                for address, account
                in sorted(self._accounts.items())
            },
        }

    @classmethod
    def restore(cls, state):
        if type(state["version"]) is not int:
            raise ValueError("Invalid version")

        if state["version"] != 1:
            raise ValueError("Unsupported version")

        ledger = cls()
        fees = state["fees"]

        if type(fees) is not int or fees < 0:
            raise ValueError("Invalid fees")

        ledger._fees = fees

        for address, data in state["accounts"].items():
            if not valid_address(address):
                raise ValueError("Invalid address")

            balance = data["balance"]
            nonce = data["nonce"]
            bonded = data.get("bonded", 0)
            if type(bonded) is not int or bonded < 0:
                raise ValueError("Invalid bonded balance")

            if type(balance) is not int or balance < 0:
                raise ValueError("Invalid balance")

            if type(nonce) is not int or not 0 <= nonce <= 2**64:
                raise ValueError("Invalid nonce")

            ledger._accounts[address] = Account(
                balance, nonce, bonded
            )

        if ledger.total_supply > MAX_SUPPLY:
            raise ValueError("Supply cap exceeded")

        return ledger

    def bonded(self, address):
        return self.account(address).bonded

    def _bond(self, address, amount, nonce):
        if not valid_address(address):
            raise ValueError("Invalid address")

        if type(amount) is not int or amount <= 0:
            raise ValueError("Invalid bond amount")

        account = self.account(address)

        if type(nonce) is not int or nonce != account.nonce:
            raise ValueError("Invalid nonce")

        if nonce >= 2**64:
            raise ValueError("Nonce exhausted")

        if account.balance < amount:
            raise ValueError("Insufficient balance")

        self._accounts[address] = Account(
            balance=account.balance - amount,
            nonce=account.nonce + 1,
            bonded=account.bonded + amount,
        )

    def _consume_nonce(self, address, nonce):
        account = self.account(address)

        if type(nonce) is not int:
            raise ValueError("Invalid nonce")

        if nonce != account.nonce or nonce >= 2**64:
            raise ValueError("Invalid nonce")

        self._accounts[address] = Account(
            balance=account.balance,
            nonce=account.nonce + 1,
            bonded=account.bonded,
        )

    def _release_bond(self, address, amount):
        account = self.account(address)

        if type(amount) is not int or amount <= 0:
            raise ValueError("Invalid release amount")

        if account.bonded < amount:
            raise ValueError("Insufficient bonded funds")

        self._accounts[address] = Account(
            balance=account.balance + amount,
            nonce=account.nonce,
            bonded=account.bonded - amount,
        )

    def _distribute_fees(self, payouts):
        total = 0

        for address, amount in payouts.items():
            if not valid_address(address):
                raise ValueError("Invalid reward address")

            if type(amount) is not int or amount < 0:
                raise ValueError("Invalid reward amount")

            total += amount

        if total > self._fees:
            raise ValueError("Insufficient reward funds")

        for address, amount in payouts.items():
            if amount == 0:
                continue

            account = self.account(address)

            self._accounts[address] = Account(
                balance=account.balance + amount,
                nonce=account.nonce,
                bonded=account.bonded,
            )

        self._fees -= total
        return total
