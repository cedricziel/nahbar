#!/usr/bin/env python3
"""Serve a Flutter web build with history fallback, for demos and screenshots.

    python3 scripts/serve_spa.py 8088 apps/app/build/web

Every path that names no file returns `index.html`, so a deep link such as
`/day-review?demo=3` opens the app instead of a 404.
"""

import http.server
import os
import sys


def main():
    if len(sys.argv) != 3:
        sys.exit("usage: serve_spa.py <port> <web-build-dir>")
    port, root = int(sys.argv[1]), sys.argv[2]
    if not os.path.isfile(os.path.join(root, "index.html")):
        sys.exit(f"{root}: no index.html; build the web app first")

    class Handler(http.server.SimpleHTTPRequestHandler):
        def __init__(self, *args, **kwargs):
            super().__init__(*args, directory=root, **kwargs)

        def do_GET(self):
            path = self.translate_path(self.path)
            if not os.path.exists(path):
                # A missing file with an extension is a broken asset, not a
                # route; let the server answer 404 so a broken build is visible.
                if os.path.splitext(path)[1]:
                    return super().do_GET()
                self.path = "/index.html"
            return super().do_GET()

        def log_message(self, *args):
            pass

    print(f"serving {root} at http://127.0.0.1:{port}", flush=True)
    http.server.ThreadingHTTPServer(("127.0.0.1", port), Handler).serve_forever()


if __name__ == "__main__":
    main()
