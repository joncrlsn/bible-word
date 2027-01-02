#!/usr/bin/env python3
"""Browser test for the Clear fields control.

Requires the app running (default http://localhost:8080/) and chromedriver
(default http://localhost:9515).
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
          localStorage.removeItem('bible-word-form');
          document.getElementById('template').value = 'english';
          document.getElementById('ref').value = 'John 3:16';
          document.getElementById('word').value = 'loved';
          document.getElementById('translation').value = 'WEB';
          document.getElementById('effort').value = 'medium';
          document.getElementById('raw').checked = true;
          document.getElementById('clear-fields').click();
          return true;
        """)
        wd.expect('cleared fields', wd.js(session, """return [
          document.getElementById('template').value,
          document.getElementById('ref').value,
          document.getElementById('word').value,
          document.getElementById('translation').value,
          document.getElementById('effort').value,
          document.getElementById('raw').checked
        ].join('|');"""), 'greek-nt|||KJV|medium|true')
        wd.expect('saved form', wd.js(session, """return [
          JSON.parse(localStorage.getItem('bible-word-form')).template,
          JSON.parse(localStorage.getItem('bible-word-form')).ref,
          JSON.parse(localStorage.getItem('bible-word-form')).translation,
          JSON.parse(localStorage.getItem('bible-word-form')).effort,
          JSON.parse(localStorage.getItem('bible-word-form')).raw
        ].join('|');"""), 'greek-nt||KJV|medium|true')
    finally:
        wd.delete_session(session)


if __name__ == '__main__':
    main()
