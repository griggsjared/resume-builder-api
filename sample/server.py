"""Sample resume app: renders a profile from the Resume Builder API server-side."""

import html
import json
import os
import time
import urllib.error
import urllib.request
from datetime import datetime
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

API_BASE = os.environ.get("API_BASE_URL", "https://resume-builder-api.jaredgriggs.dev")
EMAIL = os.environ.get("DEMO_EMAIL", "demo@example.com")
PASSWORD = os.environ.get("DEMO_PASSWORD", "DemoPass2026!x9")
SUBJECT_ID = os.environ.get(
    "SUBJECT_ID", "01a296d6-7aa8-762d-896a-1a16bd74e0e7"
)

_token = {"value": None, "expires_at": 0.0}
_cache = {"data": None, "at": 0.0}


def api(method, path, body=None, token=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(API_BASE + path, data=data, method=method)
    req.add_header("User-Agent", "curl/8.5.0")
    if data:
        req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", f"Bearer {token}")
    with urllib.request.urlopen(req, timeout=20) as res:
        return json.loads(res.read() or b"{}")


def get_token():
    if _token["value"] and time.time() < _token["expires_at"] - 60:
        return _token["value"]
    login = api("POST", "/auth/login", {"email": EMAIL, "password": PASSWORD})
    _token["value"] = login["access_token"]
    _token["expires_at"] = time.time() + login.get("expires_in", 3600)
    return _token["value"]


def fetch_profile():
    if _cache["data"] and time.time() - _cache["at"] < 60:
        return _cache["data"]
    token = get_token()
    subject = api("GET", f"/subjects/{SUBJECT_ID}", token=token)
    data = {
        "subject": subject,
        "skills": api("GET", f"/subjects/{SUBJECT_ID}/skills?per_page=100", token=token)["items"],
        "highlights": api("GET", f"/subjects/{SUBJECT_ID}/highlights?per_page=100", token=token)["items"],
        "employers": api("GET", f"/subjects/{SUBJECT_ID}/employers?per_page=100", token=token)["items"],
        "educations": api("GET", f"/subjects/{SUBJECT_ID}/educations?per_page=100", token=token)["items"],
    }
    for employer in data["employers"]:
        employer["highlights"] = api(
            "GET", f"/subjects/{SUBJECT_ID}/employers/{employer['id']}/highlights?per_page=100", token=token
        )["items"]
    for education in data["educations"]:
        education["highlights"] = api(
            "GET", f"/subjects/{SUBJECT_ID}/educations/{education['id']}/highlights?per_page=100", token=token
        )["items"]
    _cache.update(data=data, at=time.time())
    return data


def fmt_date(iso):
    if not iso:
        return "Present"
    return datetime.fromisoformat(iso.replace("Z", "+00:00")).strftime("%b %Y")


def date_range(item):
    return f"{fmt_date(item.get('started_at'))} – {fmt_date(item.get('ended_at'))}"


def esc(value):
    return html.escape(str(value), quote=True)


def bullets(items):
    if not items:
        return ""
    lis = "".join(f"<li>{esc(i['content'])}</li>" for i in items)
    return f"<ul>{lis}</ul>"


def render(data):
    s = data["subject"]
    full_name = " ".join(p for p in [s.get("first_name"), s.get("last_name")] if p)
    contact_parts = [
        p for p in [s.get("email"), s.get("phone_number"),
                    ", ".join(p for p in [s.get("city"), s.get("state")] if p)] if p
    ]
    contact = '<span class="sep">·</span>'.join(esc(p) for p in contact_parts)

    out = [f"""<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{esc(full_name)} — Résumé</title>
<style>
  :root {{ --ink:#17202a; --muted:#5b6b7a; --accent:#0f766e; --line:#e3e8ec; }}
  * {{ box-sizing:border-box; }}
  body {{ margin:0; font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,Helvetica,Arial,sans-serif; color:var(--ink); background:#eef1f3; }}
  main {{ max-width:860px; margin:2.5rem auto; background:#fff; border-radius:10px; box-shadow:0 4px 24px rgba(15,40,60,.10); overflow:hidden; }}
  header {{ padding:2.6rem 3rem 1.8rem; border-top:6px solid var(--accent); }}
  h1 {{ margin:0; font-size:2.3rem; font-weight:750; letter-spacing:-.01em; }}
  .title {{ margin-top:.3rem; font-size:1.15rem; font-weight:600; color:var(--accent); }}
  .contact {{ margin-top:.9rem; font-size:.92rem; color:var(--muted); }}
  .contact .sep {{ margin:0 .55em; color:#b9c4cc; }}
  section {{ padding:0 3rem; }}
  section:last-of-type {{ padding-bottom:2.4rem; }}
  h2 {{ margin:1.9rem 0 .9rem; font-size:.85rem; font-weight:700; letter-spacing:.16em; text-transform:uppercase; color:var(--accent); }}
  p {{ line-height:1.6; margin:.4rem 0; }}
  ul {{ margin:.45rem 0 .2rem; padding-left:1.15rem; line-height:1.55; }}
  li {{ margin:.2rem 0; }}
  .row {{ display:flex; justify-content:space-between; align-items:baseline; flex-wrap:wrap; gap:.2rem 1rem; }}
  .org {{ font-size:1.08rem; font-weight:700; }}
  .dates {{ font-size:.85rem; color:var(--muted); white-space:nowrap; }}
  .place {{ color:var(--muted); font-size:.95rem; }}
  .entry {{ margin-bottom:1.3rem; }}
  .chips {{ display:flex; flex-wrap:wrap; gap:.45rem; }}
  .chip {{ padding:.32rem .75rem; background:#f0f6f5; border:1px solid #cfdfdb; border-radius:999px; font-size:.87rem; }}
  .chip small {{ color:var(--muted); }}
  footer {{ padding:1.2rem 3rem 1.8rem; font-size:.82rem; color:var(--muted); border-top:1px solid var(--line); }}
  @media print {{ body{{background:#fff;}} main{{box-shadow:none;margin:0;border-radius:0;}} }}
  @media (max-width:640px) {{ main{{margin:0;border-radius:0;}} header,section,footer{{padding-left:1.4rem;padding-right:1.4rem;}} }}
</style>
</head>
<body>
<main>
<header>
  <h1>{esc(full_name)}</h1>"""]
    if s.get("title"):
        out.append(f'<div class="title">{esc(s["title"])}</div>')
    if contact:
        out.append(f'<div class="contact">{contact}</div>')
    out.append("</header>")

    if s.get("overview"):
        out.append(f"<section><h2>Summary</h2><p>{esc(s['overview'])}</p></section>")

    if data["employers"]:
        out.append("<section><h2>Experience</h2>")
        for job in data["employers"]:
            place = ", ".join(p for p in [job.get("city"), job.get("state")] if p)
            out.append(
                f'<div class="entry"><div class="row"><span class="org">{esc(job["name"])}</span>'
                f'<span class="dates">{esc(date_range(job))}</span></div>'
                + (f'<div class="place">{esc(place)}</div>' if place else "")
                + bullets(job.get("highlights", []))
                + "</div>"
            )
        out.append("</section>")

    if data["skills"]:
        chips = "".join(
            f'<span class="chip">{esc(sk["name"])}'
            + (f"<small> · {esc(sk['category'])}</small>" if sk.get("category") else "")
            + "</span>"
            for sk in data["skills"]
        )
        out.append(f'<section><h2>Skills</h2><div class="chips">{chips}</div></section>')

    if data["highlights"]:
        out.append(f"<section><h2>Highlights</h2>{bullets(data['highlights'])}</section>")

    if data["educations"]:
        out.append("<section><h2>Education</h2>")
        for school in data["educations"]:
            degree = " and ".join(d for d in [school.get("major_degree"), school.get("minor_degree")] if d)
            place = ", ".join(p for p in [school.get("city"), school.get("state")] if p)
            sub = " — ".join(p for p in [degree, place] if p)
            out.append(
                f'<div class="entry"><div class="row"><span class="org">{esc(school["name"])}</span>'
                f'<span class="dates">{esc(date_range(school))}</span></div>'
                + (f'<div class="place">{esc(sub)}</div>' if sub else "")
                + bullets(school.get("highlights", []))
                + "</div>"
            )
        out.append("</section>")

    out.append("<footer>Rendered server-side from the Resume Builder API.</footer></main></body></html>")
    return "".join(out)


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path != "/":
            self.send_response(404)
            self.end_headers()
            self.wfile.write(b"Not Found")
            return
        try:
            body = render(fetch_profile()).encode()
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)
        except Exception as exc:  # keep the failure visible instead of a stack trace page
            body = f"Could not load the résumé from the API: {esc(exc)}".encode()
            self.send_response(502)
            self.send_header("Content-Type", "text/plain; charset=utf-8")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

    def log_message(self, *args):
        pass


if __name__ == "__main__":
    port = int(os.environ.get("PORT", "8000"))
    ThreadingHTTPServer(("0.0.0.0", port), Handler).serve_forever()
