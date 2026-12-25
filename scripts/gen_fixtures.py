#!/usr/bin/env python3
"""Generate deterministic benchmark fixtures (seed=42) for gui-agent-bench."""
import csv
import datetime
import pathlib
import random

OUT = pathlib.Path(__file__).resolve().parent.parent / "fixtures" / "sample_50k.csv"
OUT.parent.mkdir(parents=True, exist_ok=True)

rng = random.Random(42)
regions = ["Tokyo", "Osaka", "London", "New York", "San Francisco", "Berlin", "Singapore", "Sydney"]
categories = ["Hardware", "Software", "Services", "Training", "Support", "Cloud"]
products = [
    "Pro Display", "Dev License", "Team Plan", "Audit Pack",
    "Priority SLA", "Compute Node", "Edge Gateway", "Analytics Suite",
]
statuses = ["Paid", "Pending", "Refunded", "Overdue", "Draft"]
notes_pool = [
    "Standard renewal",
    "Annual contract",
    "Expedited onboarding requested",
    "Multi-region invoice",
    "Discount applied (10%)",
    "Follow-up with procurement",
    "Auto-billed via Stripe",
    "PO #88412 verified",
]

start = datetime.datetime(2025, 1, 1, 0, 0, 0)
with OUT.open("w", newline="", encoding="utf-8") as f:
    w = csv.writer(f)
    w.writerow(["id", "timestamp", "region", "category", "product", "amount_usd", "status", "notes"])
    for i in range(1, 50001):
        ts = start + datetime.timedelta(minutes=i * 11)
        w.writerow([
            f"INV-{i:06d}",
            ts.strftime("%Y-%m-%d %H:%M"),
            rng.choice(regions),
            rng.choice(categories),
            rng.choice(products),
            f"{rng.uniform(19.0, 9850.0):.2f}",
            rng.choice(statuses),
            rng.choice(notes_pool),
        ])

print(f"Wrote {OUT} ({OUT.stat().st_size:,} bytes)")
