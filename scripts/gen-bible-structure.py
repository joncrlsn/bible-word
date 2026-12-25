#!/usr/bin/env python3
"""Generate bible-structure.json for the verse picker.

Fetches the KJV verse structure (book order, names, chapter/verse counts)
from thiagobodruk/bible on GitHub and the book IDs from bible-api.com,
then writes a compact JSON the app embeds and serves to the browser.

Usage: python3 scripts/gen-bible-structure.py
"""

import json
import re
import sys
import time
import urllib.request

KJV_URL = "https://raw.githubusercontent.com/thiagobodruk/bible/master/json/en_kjv.json"
BIBLEAPI_URL = "https://bible-api.com/data/web"
OUT = "bible-structure.json"

# Common English names/abbreviations users type, mapped to canonical KJV
# book names. The first entry becomes the book's "abbrev"; all are matched
# by the reference autocomplete. Deliberately excludes ambiguous codes
# (e.g. bare "jo", "sl", "ap") that collide across books.
ALIASES = {
    "Genesis": ["gen", "ge"],
    "Exodus": ["ex", "exo"],
    "Leviticus": ["lev"],
    "Numbers": ["num"],
    "Deuteronomy": ["deut", "de"],
    "Joshua": ["josh", "jos"],
    "Judges": ["judg", "jdgs"],
    "Ruth": ["rut"],
    "1 Samuel": ["1sam", "1sa", "1 sam"],
    "2 Samuel": ["2sam", "2sa", "2 sam"],
    "1 Kings": ["1kgs", "1ki", "1 kgs"],
    "2 Kings": ["2kgs", "2ki", "2 kgs"],
    "1 Chronicles": ["1chr", "1ch", "1 chr"],
    "2 Chronicles": ["2chr", "2ch", "2 chr"],
    "Ezra": ["ezr"],
    "Nehemiah": ["neh"],
    "Esther": ["est", "esth"],
    "Job": [],
    "Psalms": ["ps", "psa", "psalm"],
    "Proverbs": ["prov", "pr"],
    "Ecclesiastes": ["ecc", "eccl"],
    "Song of Solomon": ["song", "cant", "sng", "song of songs", "canticles"],
    "Isaiah": ["isa"],
    "Jeremiah": ["jer", "je"],
    "Lamentations": ["lam"],
    "Ezekiel": ["ezek", "eze", "ez"],
    "Daniel": ["dan", "da"],
    "Hosea": ["hos"],
    "Joel": ["jl"],
    "Amos": ["am"],
    "Obadiah": ["obad", "ob"],
    "Jonah": ["jon", "jonah"],
    "Micah": ["mic"],
    "Nahum": ["nah"],
    "Habakkuk": ["hab"],
    "Zephaniah": ["zeph", "zep"],
    "Haggai": ["hag"],
    "Zechariah": ["zech", "zac"],
    "Malachi": ["mal"],
    "Matthew": ["matt", "mt"],
    "Mark": ["mk", "mr"],
    "Luke": ["lk"],
    "John": ["jn", "joh"],
    "Acts": ["ac"],
    "Romans": ["rom", "ro"],
    "1 Corinthians": ["1cor", "1co", "1 cor"],
    "2 Corinthians": ["2cor", "2co", "2 cor"],
    "Galatians": ["gal", "gl"],
    "Ephesians": ["eph"],
    "Philippians": ["phil", "php"],
    "Colossians": ["col"],
    "1 Thessalonians": ["1thess", "1th", "1 thess"],
    "2 Thessalonians": ["2thess", "2th", "2 thess"],
    "1 Timothy": ["1tim", "1ti", "1 tim"],
    "2 Timothy": ["2tim", "2ti", "2 tim"],
    "Titus": ["tit", "tis"],
    "Philemon": ["philem", "phm"],
    "Hebrews": ["heb"],
    "James": ["jas"],
    "1 Peter": ["1pet", "1pe", "1pt", "1 pet"],
    "2 Peter": ["2pet", "2pe", "2pt", "2 pet"],
    "1 John": ["1john", "1jn", "1jo"],
    "2 John": ["2john", "2jn", "2jo"],
    "3 John": ["3john", "3jn", "3jo"],
    "Jude": ["jd"],
    "Revelation": ["rev", "re"],
}


def fetch_json(url, retries=5):
    for attempt in range(retries):
        try:
            req = urllib.request.Request(url, headers={"User-Agent": "bible-word-gen/1.0"})
            with urllib.request.urlopen(req, timeout=30) as r:
                return json.load(r)
        except Exception as e:
            if attempt == retries - 1:
                raise
            wait = 10 * (attempt + 1)
            print(f"  retry {attempt + 1}/{retries} after error: {e} (waiting {wait}s)", file=sys.stderr)
            time.sleep(wait)


def norm(name):
    return re.sub(r"[^a-z0-9]", "", name.lower())


def main():
    print("Fetching KJV structure from GitHub...")
    kjv = fetch_json(KJV_URL)
    print(f"  {len(kjv)} books")

    print("Fetching bible-api.com book list...")
    api_books = fetch_json(BIBLEAPI_URL)["books"]
    api_by_name = {norm(b["name"]): b["id"] for b in api_books}
    print(f"  {len(api_books)} books")

    out = []
    missing = []
    for i, book in enumerate(kjv):
        name = book["name"]
        book_id = api_by_name.get(norm(name))
        if not book_id:
            missing.append(name)
            continue
        aliases = ALIASES.get(name, [])
        out.append({
            "id": book_id,
            "name": name,
            "abbrev": aliases[0] if aliases else "",
            "testament": "ot" if i < 39 else "nt",
            "aliases": aliases[1:],
            "chapters": [len(ch) for ch in book["chapters"]],
        })

    if missing:
        print(f"WARNING: no bible-api id for: {missing}", file=sys.stderr)

    with open(OUT, "w") as f:
        json.dump(out, f, separators=(",", ":"))
    total_chapters = sum(len(b["chapters"]) for b in out)
    total_verses = sum(sum(b["chapters"]) for b in out)
    print(f"Wrote {OUT}: {len(out)} books, {total_chapters} chapters, {total_verses} verses")


if __name__ == "__main__":
    main()
