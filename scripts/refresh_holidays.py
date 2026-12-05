#!/usr/bin/env python3
"""Generate data/holidays/<market>/<year>.yaml from exchange_calendars.

Usage: python scripts/refresh_holidays.py --year 2027 [--out-dir data/holidays]

For each supported market, emits a YAML file listing closed days and
(where supported by the market's half_day_schedule) half-days. All generated
calendars require human review before merge.
"""

import argparse
import datetime as dt
import sys
from pathlib import Path

import exchange_calendars as ec
import yaml

# Map our MarketType -> (exchange_calendars code or None if hand-curated, data dir).
MARKETS: dict[str, tuple[str | None, str]] = {
    "NASDAQ":      ("XNAS", "nasdaq"),
    "HKEX":        ("XHKG", "hkex"),
    "ChinaAShare": ("XSHG", "china-ashare"),
    "TSE":         ("XTKS", "tse"),
    "TWSE":        ("XTAI", "twse"),
    "KRX":         ("XKRX", "krx"),
    "CME":         ("CME", "cme"),
    "ICE":         ("IEPA", "ice"),
    "Rates":       ("XNYS", "rates"),
    "Metals":      ("CME", "metals"),
    "FX":          (None, "fx"),
    "FXCMUKOil":   (None, "fxcmukoil"),
    "FXCMUSOil":   (None, "fxcmusoil"),
}

# Known half-day markets and their fallback "early close" detection.
# exchange_calendars exposes .early_closes for NYSE/NASDAQ/HKEX/CME; add any
# manual overrides here when needed (reviewer verifies every year).
MANUAL_HALF_DAYS: dict[str, dict[dt.date, str]] = {
    "HKEX": {
        # date -> name. Lunar New Year Eve, Christmas Eve, and New Year's Eve.
    },
}


def markets_with_half_day(markets_dir: Path) -> set[str]:
    """Return market names that define half_day_schedule in data/markets/*.yaml."""
    supported: set[str] = set()
    if not markets_dir.is_dir():
        return supported
    for path in sorted(markets_dir.glob("*.yaml")):
        doc = yaml.safe_load(path.read_text(encoding="utf-8"))
        if isinstance(doc, dict) and doc.get("half_day_schedule"):
            market = doc.get("market")
            if isinstance(market, str):
                supported.add(market)
    return supported


def hand_curated_holidays(year: int) -> tuple[list[dict], list[str]]:
    """Default holiday list for OTC/broker markets without an exchange_calendars entry."""
    comments = [
        f"Hand-curated closures for {year} (no exchange_calendars calendar exists).",
        "Reviewer: verify observed dates if New Year's Day or Christmas falls on a weekend.",
    ]
    entries = [
        {"date": f"{year}-01-01", "name": "New Year's Day", "type": "closed"},
        {"date": f"{year}-12-25", "name": "Christmas Day", "type": "closed"},
    ]
    return entries, comments


def holidays_for(
    market: str, year: int, allow_half_day: bool
) -> tuple[list[dict], list[str]]:
    ec_code, _ = MARKETS[market]
    if ec_code is None:
        return hand_curated_holidays(year)

    start = dt.date(year, 1, 1)
    end = dt.date(year, 12, 31)
    try:
        cal = ec.get_calendar(ec_code, start=start, end=end)
    except ValueError as exc:
        print(
            f"warning: {market} ({ec_code}) unavailable for {year}: {exc}",
            file=sys.stderr,
        )
        return [], [
            f"TODO: exchange_calendars ({ec_code}) does not cover {year} yet ({exc}).",
            "Populate manually from the official exchange holiday schedule before merging.",
        ]

    all_dates = {d.date() for d in cal.sessions if start <= d.date() <= end}
    calendar_days = {start + dt.timedelta(days=i) for i in range((end - start).days + 1)}
    closed_weekdays = {
        d for d in calendar_days if d.weekday() < 5 and d not in all_dates
    }

    early: set[dt.date] = set()
    if allow_half_day:
        if hasattr(cal, "early_closes") and cal.early_closes is not None:
            early = {ts.date() for ts in cal.early_closes if start <= ts.date() <= end}
        for d in MANUAL_HALF_DAYS.get(market, {}):
            if start <= d <= end:
                early.add(d)

    entries = []
    for d in sorted(closed_weekdays):
        entries.append({
            "date": d.isoformat(),
            "name": holiday_name(cal, d),
            "type": "closed",
        })
    for d in sorted(early):
        # Override a closed entry if this date appeared there (unlikely).
        entries = [e for e in entries if e["date"] != d.isoformat()]
        entries.append({
            "date": d.isoformat(),
            "name": MANUAL_HALF_DAYS.get(market, {}).get(d) or "Early close",
            "type": "half_day",
        })
    entries.sort(key=lambda e: e["date"])
    return entries, []


def holiday_name(cal, date: dt.date) -> str:
    # exchange_calendars doesn't expose names directly; fall back to generic.
    return "Market holiday"


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--year", type=int, required=True)
    ap.add_argument("--out-dir", type=Path, default=Path("data/holidays"))
    ap.add_argument("--markets-dir", type=Path, default=Path("data/markets"))
    args = ap.parse_args()

    half_day_markets = markets_with_half_day(args.markets_dir)

    for market, (_, subdir) in MARKETS.items():
        out = args.out_dir / subdir / f"{args.year}.yaml"
        out.parent.mkdir(parents=True, exist_ok=True)
        holidays, comments = holidays_for(
            market, args.year, allow_half_day=market in half_day_markets
        )
        payload = {
            "market": market,
            "year": args.year,
            "holidays": holidays,
        }
        with out.open("w", encoding="utf-8") as f:
            for line in comments:
                f.write(f"# {line}\n")
            yaml.safe_dump(payload, f, sort_keys=False, allow_unicode=True)
        print(f"wrote {out} ({len(payload['holidays'])} entries)")


if __name__ == "__main__":
    main()
