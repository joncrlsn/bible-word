#!/usr/bin/env python3
"""Browser test for debug-gated prompt/effort/raw UI.

Requires the app running (default http://localhost:8080/) and chromedriver
(default http://localhost:9515). Injects a fake history entry so no Parallel
API call is made.
"""

import os
import sys

sys.path.insert(0, os.path.dirname(__file__))
import wd


def add_and_open(session):
    wd.js(session, """
      localStorage.removeItem('bible-word-parallel-history-v1');
      addHistoryEntry(
        {template:'greek-nt', ref:'John 3:16', word:'loved', translation:'KJV', effort:'low', raw:false},
        {prompt:'Secret prompt', answer:'A', answer_html:'<p>A</p>', citations:[]},
        'Greek NT'
      );
      document.querySelector('#history-list .history-open').click();
      return true;
    """)


def main():
    session = wd.new_session()
    try:
        wd.open_app(session)
        add_and_open(session)
        wd.ok('default prompt hidden', wd.js(session, "return document.getElementById('prompt-section').classList.contains('hidden');"))
        wd.ok('default effort hidden', wd.js(session, "return document.getElementById('effort-field').classList.contains('hidden');"))

        base = wd.APP_URL if wd.APP_URL.endswith('/') else wd.APP_URL + '/'
        wd.open_app(session, base + '?debug')
        add_and_open(session)
        wd.ok('debug prompt visible', not wd.js(session, "return document.getElementById('prompt-section').classList.contains('hidden');"))
        wd.expect('debug prompt text', wd.js(session, "return document.getElementById('prompt-text').textContent;"), 'Secret prompt')
        wd.ok('debug effort visible', not wd.js(session, "return document.getElementById('effort-field').classList.contains('hidden');"))
    finally:
        wd.delete_session(session)


if __name__ == '__main__':
    main()
