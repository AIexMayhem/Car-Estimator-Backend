"""Exercise a disposable stack via its public API. Never point at production."""
import base64
import json
import os
import secrets
from concurrent.futures import ThreadPoolExecutor
from urllib.error import HTTPError
from urllib.request import Request, urlopen

BASE = os.getenv("BASE_URL", "http://127.0.0.1:4242")


def call(path, method="GET", body=None, token=None, refresh=None, expected=200):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    if refresh:
        headers["RefreshToken"] = refresh
    data = json.dumps(body).encode() if body is not None else None
    try:
        with urlopen(Request(BASE + path, data, headers, method=method), timeout=15) as result:
            code, content = result.status, result.read()
    except HTTPError as exc:
        code, content = exc.code, exc.read()
    if expected is None:
        return code, json.loads(content) if code == 200 else {}
    if code != expected:
        raise AssertionError(f"{method} {path}: expected {expected}, got {code}")
    return json.loads(content) if content and code == 200 else {}


def account():
    user = {"email": secrets.token_hex(6) + "@example.org", "password": secrets.token_hex(16)}
    uid = call("/profile/register", "POST", dict(user, fullName="Smoke Test",
               phone=str(secrets.randbelow(10**11)), birthDate="1990-04-04"))["userId"]
    session = call("/profile/login", "POST", user)
    assert session["userId"] == uid
    return session


def test():
    call("/readyz")
    first, second = account(), account()
    owner, other = first["accessToken"], second["accessToken"]
    profile = "/profile/users/" + first["userId"]
    call(profile, expected=401)
    call(profile, token=other, expected=403)
    assert call(profile, token=owner)["userId"] == first["userId"]
    path = "/feed/listings"
    call(path + "?page_size=101", expected=400)
    car = dict(make="Toyota", model_name="Camry", year=2015, price=8900,
               description=secrets.token_hex(8))
    body = {"listing": car}
    call(path, "POST", body, expected=401)
    call(path, "POST", body, "invalid", expected=401)
    listing = call(path, "POST", body, owner)["listing"]
    assert listing["seller_id"] == first["userId"]
    item = path + "/" + listing["listing_id"]
    call(item, "PUT", body, other, expected=404)
    call(item, "DELETE", token=other, expected=404)
    car["price"] = 8200
    assert call(item, "PUT", body, owner)["listing"]["posted_at"] == call(item)["listing"]["posted_at"]
    assert call(item)["listing"]["price"] == 8200
    query = path + "/search?page_size=1&query=" + car["description"]
    assert call(query + "&page_number=2")["page_metadata"]["total_items"] == 1
    fav = "/feed/users/" + first["userId"] + "/favorites"
    ref = {"listing_id": listing["listing_id"]}
    call(fav, "POST", ref, other, expected=403)
    for _ in range(2):
        call(fav, "POST", ref, owner)
    call(item, "DELETE", token=owner)
    call(item, expected=404)
    with ThreadPoolExecutor(2) as pool:
        results = list(pool.map(lambda _: call("/profile/refresh", "POST",
                       refresh=first["refreshToken"], expected=None), range(2)))
    assert sorted(code for code, _ in results) == [200, 401], [code for code, _ in results]
    current = next(data for code, data in results if code == 200)
    for session in [current, second]:
        call("/profile/unregister", "DELETE", refresh=session["refreshToken"])
        call("/profile/refresh", "POST", refresh=session["refreshToken"], expected=401)
    features = dict(make="Toyota", model="Camry", year=2015, hp=180,
                    yearSell=2022, odometer=85000, body="Sedan", color="Black")
    result = call("/prediction", "POST", features)
    assert result["price"] == 4724 and base64.b64decode(result["graph_img"]).startswith(b"\x89PNG")
    assert result == call("/prediction", "POST", features)
    call("/prediction", "POST", dict(features, hp=-1), expected=400)
    call("/prediction", "POST", dict(features, hp=100, yearSell=2023, odometer=200000), expected=422)
    print("PASS: profile, ownership, CRUD, search, favorites, refresh race, unregister, prediction")


if __name__ == "__main__":
    test()
