import json
import sqlite3
from contextlib import closing

from quantumoak.blockchain.ledger import Ledger
from quantumoak.crypto.hashing import hash512


def encode_state(ledger):
    return json.dumps(
        ledger.snapshot(),
        sort_keys=True,
        separators=(",", ":"),
    ).encode()


def state_root(ledger):
    return hash512(encode_state(ledger))


class StateStore:
    def __init__(self, path):
        self.path = str(path)

        with closing(self.connect()) as db:
            with db:
                db.execute("""
                    CREATE TABLE IF NOT EXISTS ledger_state (
                        id INTEGER PRIMARY KEY CHECK(id = 1),
                        payload BLOB NOT NULL,
                        checksum TEXT NOT NULL
                    )
                """)

    def connect(self):
        db = sqlite3.connect(self.path, timeout=10)
        db.execute("PRAGMA synchronous=FULL")
        return db

    def save(self, ledger):
        payload = encode_state(ledger)
        checksum = hash512(payload)

        with closing(self.connect()) as db:
            with db:
                db.execute("""
                    INSERT INTO ledger_state
                    (id, payload, checksum)
                    VALUES (1, ?, ?)
                    ON CONFLICT(id) DO UPDATE SET
                        payload = excluded.payload,
                        checksum = excluded.checksum
                """, (payload, checksum))

        return checksum

    def load(self):
        with closing(self.connect()) as db:
            row = db.execute("""
                SELECT payload, checksum
                FROM ledger_state WHERE id = 1
            """).fetchone()

        if row is None:
            return None

        payload, checksum = row

        if hash512(payload) != checksum:
            raise ValueError("State checksum mismatch")

        return Ledger.restore(json.loads(payload))
