import hashlib


def hash256(data: bytes) -> str:
    return hashlib.sha3_256(data).hexdigest()


def hash512(data: bytes) -> str:
    return hashlib.sha3_512(data).hexdigest()
