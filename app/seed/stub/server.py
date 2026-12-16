"""A stand-in for the vote service, so seed can run on its own.

Accepts the same requests as vote (GET /, POST / with a form, POST /api/votes
with JSON) and keeps a count in memory. GET /counts returns it.
Standard library only, so it runs on the plain python image.
"""

import json
import logging
import os
import threading
from collections import Counter
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs

counts: Counter[str] = Counter()
lock = threading.Lock()


class Handler(BaseHTTPRequestHandler):
    def do_GET(self) -> None:
        if self.path == "/counts":
            with lock:
                self.reply(200, dict(counts))
        else:
            self.reply(200, {"status": "ok"})

    def do_POST(self) -> None:
        body = self.rfile.read(int(self.headers.get("Content-Length", 0))).decode()
        if self.path == "/api/votes":
            vote = json.loads(body or "{}").get("vote")
        else:
            vote = parse_qs(body).get("vote", [None])[0]
        if vote not in ("a", "b"):
            self.reply(422, {"detail": "vote must be a or b"})
            return
        with lock:
            counts[vote] += 1
        self.reply(202 if self.path == "/api/votes" else 200, {"vote": vote})

    def reply(self, status: int, payload: dict) -> None:
        data = json.dumps(payload).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, format: str, *args: object) -> None:
        pass  # one line per request is too much at 3000 requests


class Server(ThreadingHTTPServer):
    # The default backlog of 5 refuses connections when seed sends 50 at once.
    request_queue_size = 256


if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO)
    port = int(os.getenv("PORT", "8080"))
    logging.info("vote stub listening on :%d", port)
    Server(("0.0.0.0", port), Handler).serve_forever()  # noqa: S104
