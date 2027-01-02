#!/usr/bin/env python3
"""Browser tests for browser-local Parallel AI history.

Requires the app running (default http://localhost:8080/) and chromedriver
(default http://localhost:9515). These tests inject fake history entries, so
they do not call the Parallel API.
"""

import os
import sys

sys.path.insert(0, os.path.dirname(__file__))
import wd


def main():
    session = wd.new_session()
    try:
        wd.open_app(session)
        wd.js(session, """
          localStorage.removeItem('bible-word-parallel-history-v1');
          localStorage.removeItem('bible-word-form');
          return true;
        """)

        wd.js(session, """
          addHistoryEntry(
            {template:'greek-nt', ref:'John 3:16', word:'loved', translation:'KJV', effort:'low', raw:false},
            {prompt:'Prompt one', answer:'Answer one', answer_html:'<h2>One</h2><p>Hello history</p>', citations:[{title:'Example', url:'https://example.com'}]},
            'Greek NT'
          );
          addHistoryEntry(
            {template:'english', ref:'Genesis 1:1', word:'created', translation:'WEB', effort:'low', raw:false},
            {prompt:'Prompt two', answer:'Answer two', answer_html:'<p>Second result</p>', citations:[]},
            'English'
          );
          return historyEntries.length;
        """)

        wd.expect('memory entries', wd.js(session, "return historyEntries.length;"), 2)
        wd.expect('stored entries', wd.js(session, "return JSON.parse(localStorage.getItem('bible-word-parallel-history-v1')).entries.length;"), 2)
        wd.expect('rendered items', wd.js(session, "return document.querySelectorAll('#history-list li').length;"), 2)
        wd.expect('newest first title', wd.js(session, "return document.querySelector('#history-list .history-open span').textContent;"), 'English — Genesis 1:1 — created (WEB)')

        wd.js(session, "document.querySelector('#history-list .history-open').click(); return true;")
        wd.ok('result visible', wd.js(session, "return !document.getElementById('result').classList.contains('hidden');"))
        wd.ok('history badge', 'From Parallel AI history' in wd.js(session, "return document.getElementById('result-badge').textContent;"))
        wd.expect('saved answer', wd.js(session, "return document.getElementById('answer-text').textContent;"), 'Second result')
        wd.ok('sources hidden', wd.js(session, "return document.getElementById('sources-section').classList.contains('hidden');"))

        wd.js(session, "document.querySelector('#history-list .history-form').click(); return true;")
        wd.expect('form restored', wd.js(session, """return [
          document.getElementById('template').value,
          document.getElementById('ref').value,
          document.getElementById('word').value,
          document.getElementById('translation').value
        ].join('|');"""), 'english|Genesis 1:1|created|WEB')

        wd.js(session, "document.querySelector('#history-list .history-delete').click(); return true;")
        wd.expect('after delete', wd.js(session, "return [historyEntries.length, document.querySelectorAll('#history-list li').length].join('/');"), '1/1')

        wd.js(session, "window.confirm = () => true; document.getElementById('history-clear').click(); return true;")
        wd.expect('after clear', wd.js(session, "return [historyEntries.length, document.querySelectorAll('#history-list li').length].join('/');"), '0/0')
        wd.expect('cleared storage', wd.js(session, "return localStorage.getItem('bible-word-parallel-history-v1');"), '{"version":1,"entries":[]}')

        wd.js(session, """
          for (let i = 1; i <= 12; i++) {
            addHistoryEntry(
              {template:'english', ref:'Genesis 1:' + i, word:'word' + i, translation:'KJV', effort:'low', raw:false},
              {prompt:'P' + i, answer:'A' + i, answer_html:'<p>A' + i + '</p>', citations:[]},
              'English'
            );
          }
          return historyEntries.length;
        """)
        wd.expect('cap memory', wd.js(session, "return historyEntries.length;"), 10)
        wd.expect('cap stored', wd.js(session, "return JSON.parse(localStorage.getItem('bible-word-parallel-history-v1')).entries.length;"), 10)
        wd.expect('cap newest', wd.js(session, "return historyEntries[0].word;"), 'word12')

        wd.js(session, "localStorage.setItem('bible-word-parallel-history-v1', '{bad json'); return true;")
        wd.open_app(session)
        wd.expect('malformed entries', wd.js(session, "return historyEntries.length;"), 0)
        wd.expect('malformed items', wd.js(session, "return document.querySelectorAll('#history-list li').length;"), 0)
        wd.ok('malformed empty visible', not wd.js(session, "return document.getElementById('history-empty').classList.contains('hidden');"))

        wd.js(session, """
          addHistoryEntry(
            {template:'english', ref:'Exodus 3:14', word:'I AM', translation:'KJV', effort:'high', raw:true},
            {prompt:'Raw prompt', raw:{output:[{type:'message', marker:'raw-marker'}]}},
            'English'
          );
          return true;
        """)
        wd.js(session, "document.querySelector('#history-list .history-open').click(); return true;")
        wd.ok('raw section visible', not wd.js(session, "return document.getElementById('raw-section').classList.contains('hidden');"))
        wd.ok('raw marker', 'raw-marker' in wd.js(session, "return document.getElementById('raw-json').textContent;"))
        wd.ok('history badge raw', 'From Parallel AI history' in wd.js(session, "return document.getElementById('result-badge').textContent;"))

        wd.js(session, "document.querySelector('#history-list .history-form').click(); return true;")
        wd.expect('raw form restored', wd.js(session, "return [document.getElementById('raw').checked, document.getElementById('effort').value].join('/');"), 'true/high')
    finally:
        wd.delete_session(session)


if __name__ == '__main__':
    main()
