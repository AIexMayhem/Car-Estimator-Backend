"""Small concurrency check against a local, disposable instance."""
import statistics
import time
from concurrent.futures import ThreadPoolExecutor
from urllib.parse import urlparse
from smoke import BASE, call


def read(_):
    start = time.monotonic()
    assert "listings" in call("/feed/listings?page_size=10")
    return (time.monotonic() - start) * 1000


if __name__ == "__main__":
    if urlparse(BASE).hostname not in ("127.0.0.1", "localhost"):
        raise SystemExit("Local test instances only")
    start = time.monotonic()
    with ThreadPoolExecutor(6) as pool:
        timings = list(pool.map(read, range(120)))
    elapsed = time.monotonic() - start
    print(f"{len(timings)} reads, {len(timings)/elapsed:.1f} req/s, "
          f"p50 {statistics.median(timings):.1f} ms, "
          f"p95 {statistics.quantiles(timings, n=100)[94]:.1f} ms")
