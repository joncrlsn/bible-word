"""Minimal WebDriver helper for optional browser UI tests.

Requires a running app and chromedriver. Configure with env vars:
  BW_APP_URL          default http://localhost:8080/
  BW_CHROMEDRIVER_URL default http://localhost:9515
  BW_CHROME_BINARY    default /usr/bin/chromium
"""

import json
import os
import time
import urllib.error
import urllib.request

APP_URL = os.environ.get("BW_APP_URL", "http://localhost:8080/")
DRIVER_URL = os.environ.get("BW_CHROMEDRIVER_URL", "http://localhost:9515")
CHROME_BINARY = os.environ.get("BW_CHROME_BINARY", "/usr/bin/chromium")


def _request(method, path, payload=None):
    data = None if payload is None else json.dumps(payload).encode()
    req = urllib.request.Request(
        DRIVER_URL + path,
        data=data,
        method=method,
        headers={"Content-Type": "application/json"},
    )
    try:
        with urllib.request.urlopen(req) as resp:
            return json.loads(resp.read())
    except urllib.error.HTTPError as e:
        body = e.read().decode("utf-8", "replace")
        try:
            parsed = json.loads(body)
        except Exception:
            parsed = {"value": body}
        raise RuntimeError(json.dumps(parsed)[:2000])


def new_session():
    caps = {
        "capabilities": {
            "alwaysMatch": {
                "browserName": "chrome",
                "goog:chromeOptions": {
                    "binary": CHROME_BINARY,
                    "args": [
                        "--headless=new",
                        "--no-sandbox",
                        "--disable-gpu",
                        "--disable-dev-shm-usage",
                    ],
                },
            }
        }
    }
    return _request("POST", "/session", caps)["value"]["sessionId"]


def delete_session(session):
    try:
        _request("DELETE", f"/session/{session}")
    except Exception:
        pass


def js(session, script, args=None):
    out = _request(
        "POST",
        f"/session/{session}/execute/sync",
        {"script": script, "args": args or []},
    )
    value = out.get("value")
    if isinstance(value, dict) and value.get("error"):
        raise RuntimeError(value.get("message") or json.dumps(value))
    return value


def navigate(session, url):
    _request("POST", f"/session/{session}/url", {"url": url})


def wait_ready(session, timeout=15):
    deadline = time.time() + timeout
    probe = (
        "return document.readyState === 'complete' && "
        "document.querySelector('#template').options.length > 0;"
    )
    while time.time() < deadline:
        if js(session, probe):
            return True
        time.sleep(0.25)
    return False


def open_app(session, url=None):
    navigate(session, url or APP_URL)
    if not wait_ready(session):
        raise RuntimeError("page did not become ready")


def expect(name, actual, expected):
    if actual != expected:
        raise AssertionError(f"{name}: expected {expected!r}, got {actual!r}")
    print(f"PASS {name}")


def ok(name, condition):
    if not condition:
        raise AssertionError(f"{name}: expected truthy, got {condition!r}")
    print(f"PASS {name}")
