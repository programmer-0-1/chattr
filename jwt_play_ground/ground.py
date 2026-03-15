import base64
import hmac
import hashlib
import json

secret_key = "idontunderstandweb"

def base64url_encode(data):
    return base64.urlsafe_b64encode(data).rstrip(b'=')

def create_jwt(payload):

    header = {
        "alg": "HS256",
        "typ": "JWT"
    }

    header_bytes = json.dumps(header).encode()
    payload_bytes = json.dumps(payload).encode()

    header_b64 = base64url_encode(header_bytes)
    payload_b64 = base64url_encode(payload_bytes)

    message = header_b64 + b"." + payload_b64
    
    signature = hmac.new(
        secret_key.encode(),
        message,
        hashlib.sha256
    ).digest()

    signature_b64 = base64url_encode(signature)

    token = message + b"." + signature_b64

    return token.decode()

def decode_jwt(token):
    header_b64, payload_b64, signature_b64 = token.split(".")
    payload_bytes = base64.urlsafe_b64decode(payload_b64 + "==")
    payload = json.loads(payload_bytes)
    return payload

def verify_jwt(token):

    header_b64, payload_b64, signature_b64 = token.split(".")
    message = (header_b64 + "." + payload_b64).encode()

    expected_signature = hmac.new(
        secret_key.encode(),
        message,
        hashlib.sha256
    ).digest()

    expected_b64 = base64url_encode(expected_signature).decode()

    if expected_b64 == signature_b64:
        return True
    else:
        return False

payload = {
    "user_id": 5,
    "username": "santosh"
}

print("\n--- WITHOUT TAMPERING TOKEN ---")

token = create_jwt(payload)
print("JWT Token:")
print(token)
data = decode_jwt(token)
print("Decoded Payload:")
print(data)
print("Is token valid?", verify_jwt(token))


print("\n--- TAMPERING TOKEN ---")

header_b64, payload_b64, signature_b64 = token.split(".")
# decode original payload
payload_bytes = base64.urlsafe_b64decode(payload_b64 + "==")
payload_data = json.loads(payload_bytes)
print("Original Payload:", payload_data)
# attacker modifies data
payload_data["user_id"] = 1
payload_data["username"] = "admin"
# re-encode payload (without recalculating signature)
print("Tampered payload", payload_data)
tampered_payload_b64 = base64url_encode(json.dumps(payload_data).encode()).decode()
tampered_token = header_b64 + "." + tampered_payload_b64 + "." + signature_b64
print("\nTampered Token:")
print(tampered_token)
print("Is token valid?", verify_jwt(tampered_token))