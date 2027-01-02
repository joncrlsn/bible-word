# Browser UI tests

Optional headless-Chromium tests for client-side behavior that `go test` does not cover: Parallel AI history, debug-gated UI, and Clear fields.

These tests inject fake history entries through the page's JavaScript, so they do **not** call the Parallel API and do not spend API quota.

## Prerequisites

- The app running locally, default `http://localhost:8080/`
- `chromedriver` running, default `http://localhost:9515`
- Chromium/Chrome installed; default binary `/usr/bin/chromium`
- Python 3 stdlib only (no Selenium or other packages)

Start the pieces you need, for example:

```sh
go run . &
chromedriver --port=9515 --allowed-origins='*' &
```

## Run

```sh
python3 tests/browser/test_parallel_history.py
python3 tests/browser/test_debug_prompt.py
python3 tests/browser/test_clear_fields.py
```

Or run them all:

```sh
for f in tests/browser/test_*.py; do python3 "$f" || exit 1; done
```

## Configuration

Environment variables:

- `BW_APP_URL` — app URL, default `http://localhost:8080/`
- `BW_CHROMEDRIVER_URL` — WebDriver URL, default `http://localhost:9515`
- `BW_CHROME_BINARY` — browser binary, default `/usr/bin/chromium`

Example:

```sh
BW_APP_URL=http://localhost:8080/ BW_CHROMEDRIVER_URL=http://localhost:9515 python3 tests/browser/test_parallel_history.py
```

## Notes

- Each script creates a fresh headless browser session, so `localStorage` starts clean.
- Chromedriver and Chromium versions must match.
- These are manual/optional tests; they are not wired into `go test` or CI.
