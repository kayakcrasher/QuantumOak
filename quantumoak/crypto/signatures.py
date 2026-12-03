import subprocess
from pathlib import Path
from tempfile import TemporaryDirectory

ALGORITHM = "ML-DSA-65"
SIGNATURE_SIZE = 3309


def _openssl(*args):
    return subprocess.run(
        ["openssl", *args],
        capture_output=True,
        check=True,
        timeout=30,
    ).stdout


def generate_keypair():
    private = _openssl(
        "genpkey", "-algorithm", ALGORITHM
    )

    with TemporaryDirectory() as tmp:
        path = Path(tmp) / "private.pem"
        path.write_bytes(private)
        public = _openssl(
            "pkey", "-in", str(path), "-pubout"
        )

    return private, public


def sign(private_key: bytes, message: bytes) -> bytes:
    with TemporaryDirectory() as tmp:
        key = Path(tmp) / "private.pem"
        data = Path(tmp) / "message"

        key.write_bytes(private_key)
        data.write_bytes(message)

        signature = _openssl(
            "pkeyutl", "-sign", "-rawin",
            "-inkey", str(key),
            "-in", str(data),
        )

        if len(signature) != SIGNATURE_SIZE:
            raise ValueError("Invalid signature size")

        return signature


def verify(public_key: bytes, message: bytes,
           signature: bytes) -> bool:

    if len(signature) != SIGNATURE_SIZE:
        return False

    with TemporaryDirectory() as tmp:
        key = Path(tmp) / "public.pem"
        data = Path(tmp) / "message"
        sig = Path(tmp) / "signature"

        key.write_bytes(public_key)
        data.write_bytes(message)
        sig.write_bytes(signature)

        try:
            _openssl(
                "pkeyutl", "-verify", "-rawin",
                "-pubin", "-inkey", str(key),
                "-in", str(data),
                "-sigfile", str(sig),
            )
            return True
        except subprocess.CalledProcessError:
            return False
