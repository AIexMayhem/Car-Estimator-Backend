"""Linear inference using the exported scikit-learn coefficients."""
import csv
import json
from io import BytesIO
from pathlib import Path

from PIL import Image, ImageDraw

from predictor.lookup import build_photo_key, build_sell_key

DATA = Path(__file__).parent / "model_data"
MODEL = json.loads((DATA / "linear_model.json").read_text())
WEIGHTS = {k.casefold(): v for k, v in MODEL["weights"].items()}
with (DATA / "pictures.csv").open(encoding="utf-8", newline="") as f:
    PICTURES = {r["Car"].casefold(): r["Pics"].split() for r in csv.DictReader(f)}
with (DATA / "sells.csv").open(encoding="utf-8", newline="") as f:
    SALES = {r["Car"].casefold(): int(r["Count"]) for r in csv.DictReader(f)}


def get_car_info(make, model, year, hp, body, yearsell, odometer, color):
    if not (1886 <= year <= yearsell <= 2100 and 0 < hp <= 10000
            and 0 <= odometer <= 10000000):
        raise ValueError("invalid numeric features")
    price = MODEL["intercept"]
    for field, value in (("year", year), ("hp", hp), ("odometer", odometer),
                         ("yearsell", yearsell)):
        price += WEIGHTS[field] * value
    for field, value in (("make", make), ("model", model), ("body", body), ("color", color)):
        key = field + "_" + value.strip().casefold()
        if key not in WEIGHTS:
            raise ValueError("unsupported " + field)
        price += WEIGHTS[key]
    return max(round(price), 0)


def get_photos(make, model, year):
    return PICTURES.get(build_photo_key(make, model, year).casefold(), [])


def get_sells(make, model):
    return SALES.get(build_sell_key(make, model).casefold(), 0)


def graph_build(make, model, year, hp, body, yearsell, odometer, color):
    years = range(max(year, yearsell - 3), min(2100, yearsell + 4) + 1)
    prices = [get_car_info(make, model, year, hp, body, y, odometer, color) for y in years]
    valid = [(y, p) for y, p in zip(years, prices) if p > 0]
    if not valid:
        raise ValueError("no positive estimates")
    years, prices = zip(*valid)
    image = Image.new("RGB", (640, 300), "#101827")
    draw = ImageDraw.Draw(image)
    ceiling = max(max(prices), 1)
    draw.text((24, 16), "Estimated price by sale year", fill="white", font_size=16)
    points = []
    for i, (y, price) in enumerate(zip(years, prices)):
        x = 48 + round(544 * i / max(len(prices) - 1, 1))
        points.append((x, 250 - round(180 * price / ceiling)))
        draw.text((x, 270), str(y), anchor="mm", fill="#cbd5e1", font_size=14)
    draw.line(points, fill="#38bdf8", width=3)
    for (x, y), price in zip(points, prices):
        draw.ellipse((x - 4, y - 4, x + 4, y + 4), fill="white")
        draw.text((x, y - 15), str(price), anchor="mm", fill="white", font_size=13)
    buf = BytesIO()
    image.save(buf, format="PNG")
    return buf.getvalue()
