import json
import sqlite3
from contextlib import closing

from quantumoak.crypto.hashing import hash512
from quantumoak.staking.state import snapshot, restore


def encode_state(engine):
    return json.dumps(
        snapshot(engine),
        sort_keys=True,
        separators=(",", ":"),
    ).encode()


def staking_root(engine):
    return hash512(encode_state(engine))


class StakingStore:
    def __init__(self, path):
        self.path = str(path)

        with closing(self.connect()) as db:
            with db:
                db.execute("""
                    CREATE TABLE IF NOT EXISTS staking_state (
                        id INTEGER PRIMARY KEY CHECK(id = 1),
                        payload BLOB NOT NULL,
                        checksum TEXT NOT NULL
                    )
                """)

    def connect(self):
        db = sqlite3.connect(self.path, timeout=10)
        db.execute("PRAGMA synchronous=FULL")
        return db

    def save(self, engine):
        payload = encode_state(engine)
        restore(json.loads(payload))
        checksum = hash512(payload)

        with closing(self.connect()) as db:
            with db:
                db.execute("""
                    INSERT INTO staking_state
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
                FROM staking_state
                WHERE id = 1
            """).fetchone()

        if row is None:
            return None

        payload, checksum = row

        if hash512(payload) != checksum:
            raise ValueError("Staking checksum mismatch")

        return restore(json.loads(payload))
