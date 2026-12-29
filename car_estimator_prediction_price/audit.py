"""Measure fit to an existing CSV. The model's training set may overlap this file."""
import csv
import json
import statistics
import sys
from collections import Counter

from predictor.analyze import get_car_info


def audit(path):
    errors = []
    skipped = Counter()
    zero = 0
    with open(path, newline="", encoding="utf-8-sig") as source:
        for row in csv.DictReader(source):
            try:
                price = float(row["Price"])
                if not price > 0:
                    raise ValueError("missing target")
                estimate = get_car_info(
                    row["Make"], row["Model"], int(row["Year"]), int(float(row["HP"])),
                    row["Body"], int(row["Yearsell"]), int(float(row["Odometer"])), row["Color"]
                )
            except (TypeError, ValueError, OverflowError) as exc:
                reason = str(exc)
                skipped[reason if reason in {"unsupported model", "unsupported make",
                    "unsupported body", "unsupported color", "invalid numeric features",
                    "missing target"} else "malformed number"] += 1
                continue
            zero += estimate == 0
            errors.append(abs(estimate - price) / price)
    if not errors:
        raise ValueError("no evaluable rows")
    return {"evaluated": len(errors), "skipped": skipped, "nonpositive": zero,
            "median_absolute_percentage_error": round(100 * statistics.median(errors), 2),
            "within_20_percent": round(100 * sum(e <= .2 for e in errors) / len(errors), 2)}


if __name__ == "__main__":
    print(json.dumps(audit(sys.argv[1]), indent=2))
