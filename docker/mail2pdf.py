#!/usr/bin/env python3
"""
mail2pdf: eine Mail (RFC 822 auf stdin) als PDF mit Kopf und ihre Anhänge als eigene Dateien.

Die Umwandlung stammt aus mail-pdf-bridge (MIT, Patrick Becher) und ist für FerrumCloud angepasst:
FerrumCloud holt die Mails selbst per IMAP und ruft dieses Programm je Mail auf.

    python3 mail2pdf.py --out <ordner> [--remote-images] < mail.eml

Ausgabe auf stdout: JSON {"subject", "messageId", "files": [Dateinamen im Ordner]}.
Fehler gehen auf stderr; der Rückgabewert ist 1, wenn gar keine Datei entstanden ist.

Sicherheit:
- WeasyPrint holt beim Zeichnen nichts von außen und liest keine lokalen Dateien: nur data:-
  Adressen sind erlaubt. Sonst könnte eine Mail mit <img src="file:///..."> Dateien des Servers
  in das PDF ziehen oder beim Öffnen Zählpixel abrufen.
- Externe Bilder werden nur mit --remote-images vorab geladen und dann eingebettet, nur über
  http und https, nur von öffentlichen Adressen (geprüft an der tatsächlich verbundenen Adresse,
  also auch nach Umleitungen und gegen DNS-Rebinding), mit Zeit- und Größenlimit.
"""

import argparse
import base64
import email
import email.policy
import http.client
import ipaddress
import json
import re
import socket
import ssl
import struct
import sys
import urllib.error
import urllib.request
from datetime import datetime
from email.header import decode_header
from email.utils import getaddresses, parsedate_to_datetime
from pathlib import Path

IMAGE_TIMEOUT = 8
IMAGE_MAX_BYTES = 5 * 1024 * 1024
IMAGES_MAX_TOTAL = 20 * 1024 * 1024
IMAGES_MAX_COUNT = 60


def log(msg: str) -> None:
    print(msg, file=sys.stderr)


# ── Hilfen (aus mail-pdf-bridge) ──────────────────────────────────────────────

def decode_str(value) -> str:
    if value is None:
        return ""
    if isinstance(value, bytes):
        value = value.decode("utf-8", errors="replace")
    result = []
    for part, charset in decode_header(str(value)):
        if isinstance(part, bytes):
            try:
                result.append(part.decode(charset or "utf-8", errors="replace"))
            except LookupError:
                result.append(part.decode("utf-8", errors="replace"))
        else:
            result.append(part)
    return "".join(result)


def safe_filename(name: str, max_len: int = 80) -> str:
    name = re.sub(r'[\\/*?:"<>|]', "_", name)
    name = re.sub(r'[^\w\s\-_.,()[\]#@+]', "", name, flags=re.UNICODE)
    name = re.sub(r'[ _]+', " ", name).strip()
    name = name.lstrip(".")
    return name[:max_len] or "unnamed"


def html_escape(s: str) -> str:
    return s.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;").replace('"', "&quot;")


def decode_part(payload: bytes, part_charset) -> str:
    candidates = []
    if part_charset:
        candidates.append(part_charset)
    meta_match = re.search(rb'(?i)<meta[^>]+charset=[\x22\x27\s]*([\w-]+)', payload)
    if meta_match:
        detected = meta_match.group(1).decode("ascii", errors="ignore")
        if detected not in candidates:
            candidates.append(detected)
    for cs in ("utf-8", "latin-1"):
        if cs not in candidates:
            candidates.append(cs)
    for charset in candidates:
        try:
            return payload.decode(charset)
        except (UnicodeDecodeError, LookupError):
            continue
    return payload.decode("latin-1", errors="replace")


def format_address(raw: str) -> str:
    parts = []
    for name, addr in getaddresses([raw]):
        name, addr = name.strip(), addr.strip()
        if name and addr and name.lower() != addr.lower():
            parts.append(f"{html_escape(name)} &lt;{html_escape(addr)}&gt;")
        elif addr:
            parts.append(html_escape(addr))
        elif name:
            parts.append(html_escape(name))
    return ", ".join(parts) if parts else html_escape(raw)


def format_date_de(raw: str) -> str:
    months = ["Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August",
              "September", "Oktober", "November", "Dezember"]
    weekdays = ["Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag", "Sonntag"]
    try:
        dt = parsedate_to_datetime(raw)
        off = dt.utcoffset()
        if off is not None:
            total = int(off.total_seconds() // 60)
            sign = "+" if total >= 0 else "-"
            hours, mins = divmod(abs(total), 60)
            tz = f"UTC{sign}{hours}" if mins == 0 else f"UTC{sign}{hours}:{mins:02d}"
        else:
            tz = "UTC"
        return f"{weekdays[dt.weekday()]}, {dt.day}. {months[dt.month - 1]} {dt.year}, {dt.strftime('%H:%M')} Uhr ({tz})"
    except Exception:
        return html_escape(raw)


def collect_cid_images(msg) -> dict:
    cid_map = {}
    for part in msg.walk():
        cid = part.get("Content-ID", "")
        if not cid or not part.get_content_type().startswith("image/"):
            continue
        payload = part.get_payload(decode=True)
        if payload is None:
            continue
        b64 = base64.b64encode(payload).decode("ascii")
        cid_map[cid.strip().strip("<>")] = f"data:{part.get_content_type()};base64,{b64}"
    return cid_map


def inline_cid_images(html: str, cid_map: dict) -> str:
    for cid, data_uri in cid_map.items():
        html = html.replace(f"cid:{cid}", data_uri)
    return html


def extract_head_styles(html: str) -> str:
    head_match = re.search(r'(?is)<head[^>]*>(.*?)</head>', html)
    if not head_match:
        return ""
    combined = "\n".join(re.findall(r'(?is)<style[^>]*>(.*?)</style>', head_match.group(1)))
    combined = re.sub(r'@charset\s+["\'][^"\']+["\'];\s*', '', combined)
    combined = re.sub(r'@media\s+only\s+screen\b[^{]*\{(?:[^{}]*|\{[^{}]*\})*\}', '', combined, flags=re.DOTALL)
    # Externe Stile und Schriften kämen sonst über @import oder url() ins Spiel; der Fetcher
    # blockt sie ohnehin, hier fallen sie gleich weg.
    combined = re.sub(r'@import[^;]+;', '', combined)
    return combined.replace("</style", "")


# ── Externe Bilder nur von öffentlichen Adressen ──────────────────────────────

def _is_public(ip: str) -> bool:
    try:
        addr = ipaddress.ip_address(ip.split("%")[0])
    except ValueError:
        return False
    return addr.is_global and not addr.is_multicast


def _public_socket(host: str, port: int, timeout):
    """Verbindet nur zu öffentlichen Adressen. Vor dem Verbinden werden alle Adressen des Namens
    geprüft (kein Anklopfen an interne Dienste), danach die tatsächlich verbundene (gegen einen
    Namen, der zwischen Prüfung und Verbindung auf eine andere Adresse zeigt)."""
    infos = socket.getaddrinfo(host, port, type=socket.SOCK_STREAM)
    if not infos or any(not _is_public(info[4][0]) for info in infos):
        raise OSError(f"blocked non-public address for {host}")
    last = None
    for family, socktype, proto, _, addr in infos:
        sock = socket.socket(family, socktype, proto)
        sock.settimeout(timeout)
        try:
            sock.connect(addr)
        except OSError as exc:
            sock.close()
            last = exc
            continue
        if not _is_public(sock.getpeername()[0]):
            sock.close()
            raise OSError(f"blocked non-public address for {host}")
        return sock
    raise last or OSError(f"cannot connect to {host}")


class _PublicHTTPConnection(http.client.HTTPConnection):
    def connect(self):
        self.sock = _public_socket(self.host, self.port, self.timeout)


class _PublicHTTPSConnection(http.client.HTTPSConnection):
    def connect(self):
        sock = _public_socket(self.host, self.port, self.timeout)
        self.sock = ssl.create_default_context().wrap_socket(sock, server_hostname=self.host)


class _PublicHTTPHandler(urllib.request.HTTPHandler):
    def http_open(self, req):
        return self.do_open(_PublicHTTPConnection, req)


class _PublicHTTPSHandler(urllib.request.HTTPSHandler):
    def https_open(self, req):
        return self.do_open(_PublicHTTPSConnection, req)


def _opener():
    # Nur http und https; kein file:, ftp: oder data: über diesen Weg.
    opener = urllib.request.OpenerDirector()
    for h in (_PublicHTTPHandler(), _PublicHTTPSHandler(), urllib.request.HTTPRedirectHandler(),
              urllib.request.HTTPErrorProcessor()):
        opener.add_handler(h)
    return opener


def fetch_and_inline_images(html: str) -> str:
    opener = _opener()
    cache: dict = {}
    budget = {"bytes": IMAGES_MAX_TOTAL, "count": IMAGES_MAX_COUNT}

    def _replace(m):
        tag, url = m.group(0), m.group(1)
        if url in cache:
            return tag.replace(url, cache[url], 1) if cache[url] else tag
        if budget["count"] <= 0 or budget["bytes"] <= 0:
            return tag
        budget["count"] -= 1
        try:
            req = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0"})
            with opener.open(req, timeout=IMAGE_TIMEOUT) as resp:
                ctype = resp.headers.get_content_type() or ""
                data = resp.read(min(IMAGE_MAX_BYTES, budget["bytes"]) + 1)
            if len(data) > IMAGE_MAX_BYTES or len(data) > budget["bytes"]:
                cache[url] = ""
                return tag
            budget["bytes"] -= len(data)
            if not ctype.startswith("image/") or ctype == "image/svg+xml":
                if data[:4] == b"\x89PNG":
                    ctype = "image/png"
                elif data[:2] == b"\xff\xd8":
                    ctype = "image/jpeg"
                elif data[:6] in (b"GIF87a", b"GIF89a"):
                    ctype = "image/gif"
                elif len(data) > 12 and data[8:12] == b"WEBP":
                    ctype = "image/webp"
                else:
                    cache[url] = ""
                    return tag
            data_uri = f"data:{ctype};base64,{base64.b64encode(data).decode('ascii')}"
            cache[url] = data_uri
            return tag.replace(url, data_uri, 1)
        except Exception as exc:
            log(f"image not loaded: {url}: {exc}")
            cache[url] = ""
            return tag

    return re.sub(r'<img\b[^>]+\bsrc=["\']?(https?://[^"\'>\s]+)["\']?', _replace, html, flags=re.IGNORECASE)


# ── Körper und HTML ───────────────────────────────────────────────────────────

def get_email_body_html(msg, remote_images: bool):
    html_part = html_cs = text_part = text_cs = None
    if msg.is_multipart():
        for part in msg.walk():
            ct = part.get_content_type()
            if "attachment" in str(part.get("Content-Disposition", "")):
                continue
            if ct == "text/html" and html_part is None:
                html_part, html_cs = part.get_payload(decode=True), part.get_content_charset()
            elif ct == "text/plain" and text_part is None:
                text_part, text_cs = part.get_payload(decode=True), part.get_content_charset()
    else:
        payload = msg.get_payload(decode=True)
        if msg.get_content_type() == "text/html":
            html_part, html_cs = payload, msg.get_content_charset()
        else:
            text_part, text_cs = payload, msg.get_content_charset()

    if html_part:
        html_str = decode_part(html_part, html_cs)
        cid_map = collect_cid_images(msg)
        if cid_map:
            html_str = inline_cid_images(html_str, cid_map)
        if remote_images:
            html_str = fetch_and_inline_images(html_str)
        return html_str
    if text_part:
        return f"<html><body><pre style='font-family:sans-serif'>{html_escape(decode_part(text_part, text_cs))}</pre></body></html>"
    return None


def _image_size(src: str):
    if not src.startswith("data:image/"):
        return None, None
    try:
        raw = base64.b64decode(src.split(",", 1)[1])
    except Exception:
        return None, None
    try:
        if raw[:4] == b"\x89PNG":
            return struct.unpack(">II", raw[16:24])
        if raw[:2] == b"\xff\xd8":
            i = 2
            while i < len(raw) - 8:
                if raw[i] != 0xff:
                    break
                marker = raw[i + 1]
                length = struct.unpack(">H", raw[i + 2:i + 4])[0]
                if marker in (0xC0, 0xC1, 0xC2):
                    h = struct.unpack(">H", raw[i + 5:i + 7])[0]
                    w = struct.unpack(">H", raw[i + 7:i + 9])[0]
                    return w, h
                i += 2 + length
        if raw[:3] == b"GIF":
            return struct.unpack("<HH", raw[6:10])
        if len(raw) > 30 and raw[8:12] == b"WEBP":
            return struct.unpack("<H", raw[26:28])[0] + 1, struct.unpack("<H", raw[28:30])[0] + 1
    except Exception:
        pass
    return None, None


def _fix_img_size(m) -> str:
    tag = m.group(0)
    style_m = re.search(r'style=["\']([^"\']+)["\']', tag, re.IGNORECASE)
    style = style_m.group(1) if style_m else ""
    strip_attrs = lambda t: re.sub(r'\s+(width|height)=["\']?\d+["\']?', '', re.sub(r'\s+style=["\'][^"\']*["\']', '', t, flags=re.IGNORECASE), flags=re.IGNORECASE)
    if "visibility:hidden" in style.replace(" ", "").lower():
        return strip_attrs(tag)[:-1] + ' style="display:none">'
    src_m = re.search(r'src=["\']([^"\'>]+)["\']', tag, re.IGNORECASE)
    if not src_m:
        return tag
    w_attr = re.search(r'width=["\']?(\d+)["\']?', tag, re.IGNORECASE)
    h_attr = re.search(r'height=["\']?(\d+)["\']?', tag, re.IGNORECASE)
    hw = int(w_attr.group(1)) if w_attr else None
    hh = int(h_attr.group(1)) if h_attr else None
    aw, ah = _image_size(src_m.group(1))
    if hw is not None and hh is not None and hw <= 4 and hh <= 4 and aw and ah and (aw > 8 or ah > 8):
        return strip_attrs(tag)[:-1] + ' style="display:none">'
    is_spacer = aw is not None and ah is not None and aw <= 4 and ah <= 4
    w = hw if hw is not None else aw
    h = hh if hh is not None else ah
    h_from_html = hh is not None
    if h_from_html and hw is not None and aw and ah and hh * aw > hw * ah:
        h_from_html = False
    tag = strip_attrs(tag)
    max_w = 600
    if w and h:
        if w > max_w:
            h = int(h * max_w / w)
            w = max_w
        if is_spacer or h_from_html:
            return tag[:-1] + f' style="display:block;width:{w}px;height:{h}px">'
        return tag[:-1] + f' style="display:block;width:{w}px;max-width:100%;height:auto">'
    if w:
        return tag[:-1] + f' style="display:block;width:{min(w, max_w)}px;max-width:100%;height:auto">'
    return tag[:-1] + ' style="display:block;max-width:100%;height:auto">'


def build_email_html(msg, remote_images: bool) -> str:
    subject = html_escape(decode_str(msg.get("Subject", "(kein Betreff)")))
    from_ = format_address(decode_str(msg.get("From", "")))
    to_ = format_address(decode_str(msg.get("To", "")))
    cc_raw = decode_str(msg.get("Cc", ""))
    date_ = format_date_de(decode_str(msg.get("Date", "")))
    body = get_email_body_html(msg, remote_images) or "<p><em>(kein Inhalt)</em></p>"
    styles = extract_head_styles(body)
    inner = re.sub(r"(?is)<head[^>]*>.*?</head>", "", body)
    inner = re.sub(r"(?i)</?html[^>]*>|</?body[^>]*>", "", inner)
    # Skripte haben in einem PDF nichts verloren (WeasyPrint führt sie ohnehin nicht aus).
    inner = re.sub(r"(?is)<script\b.*?</script>", "", inner)
    inner = re.sub(r'(?i)<img\b[^>]+>', _fix_img_size, inner)
    cc_line = f"<div><strong>Cc:</strong> {format_address(cc_raw)}</div>" if cc_raw else ""
    header = f"""
    <div style="border-bottom:1px solid #ccc;margin-bottom:1em;padding-bottom:.5em;
                font-family:sans-serif;font-size:11px;color:#444;">
        <div><strong>Von:</strong> {from_}</div>
        <div><strong>An:</strong> {to_}</div>
        {cc_line}
        <div><strong>Datum:</strong> {date_}</div>
        <div><strong>Betreff:</strong> {subject}</div>
    </div>"""
    return f"""<!DOCTYPE html>
<html><head><meta charset="utf-8">
<style>
  {styles}
  @page {{ margin: 0.7cm; size: A4; }}
  body {{ margin: 0 auto; max-width: 660px; font-family: Arial, Helvetica, "DejaVu Sans", sans-serif; }}
  img {{ max-width: 100% !important; display: block; }}
  pre {{ white-space: pre-wrap; word-break: break-word; font-size: 0.85em; }}
  table {{ max-width: 100% !important; border-collapse: collapse; }}
  td, th {{ word-break: break-word; }}
  a {{ color: inherit; text-decoration: underline; }}
</style>
</head><body>
{header}
{inner}
</body></html>"""


def _local_only_fetcher(url, timeout=10, ssl_context=None, **kwargs):
    """Nur data:-Adressen; alles andere (http, https, file) bleibt leer (WeasyPrint bis 66)."""
    from weasyprint import default_url_fetcher
    if url.startswith("data:"):
        return default_url_fetcher(url)
    return {"string": b"", "mime_type": "text/plain"}


def _url_fetcher():
    """Abrufregel für die vorhandene Fassung: ab WeasyPrint 67 eine Unterklasse von URLFetcher
    (eine Funktion scheitert dort an '_fail_on_errors'), davor die Funktion oben."""
    try:
        from weasyprint.urls import URLFetcher, URLFetcherResponse
    except ImportError:
        return _local_only_fetcher

    class LocalOnlyFetcher(URLFetcher):
        def fetch(self, url, headers=None):
            if url.startswith("data:"):
                return super().fetch(url, headers)
            return URLFetcherResponse(url, b"", {"Content-Type": "text/plain"})

    return LocalOnlyFetcher()


def convert_html_to_pdf(html: str, output: Path) -> bool:
    try:
        from weasyprint import HTML
        # Optionen als einzelne Schlüsselwörter: WeasyPrint ab Fassung 63 übergeht ein gesammeltes
        # options={...} stillschweigend. presentational_hints ist für Mails wichtig, denn
        # Rechnungen und Newsletter setzen Rahmen, Farben und Breiten über HTML-Attribute
        # (border, bgcolor, width, align) statt über CSS; ohne den Schalter fehlen sie im PDF.
        HTML(string=html, url_fetcher=_url_fetcher()).write_pdf(
            str(output), presentational_hints=True, jpeg_quality=95, optimize_images=False)
        return True
    except Exception as exc:
        log(f"WeasyPrint error: {exc}")
        return False


# ── Anhänge ───────────────────────────────────────────────────────────────────

def extract_attachments(msg, dest: Path, prefix: str) -> list:
    saved = []
    for part in msg.walk():
        ct = part.get_content_type()
        if ct.startswith("multipart/"):
            continue
        cd = str(part.get("Content-Disposition", ""))
        filename = decode_str(part.get_filename() or "")
        if not filename:
            if "attachment" not in cd:
                continue
            filename = "Anhang"
        # Eingebettete Bilder des HTML-Teils sind keine Anhänge.
        if part.get("Content-ID") and "attachment" not in cd:
            continue
        payload = part.get_payload(decode=True)
        if payload is None:
            continue
        p = Path(filename)
        ext = re.sub(r'[^\w.]', '', p.suffix.lower())[:16]
        stem = safe_filename(p.stem, 60)
        out = dest / f"{prefix}_{stem}{ext}"
        n = 1
        while out.exists():
            out = dest / f"{prefix}_{stem}_{n}{ext}"
            n += 1
        out.write_bytes(payload)
        saved.append(out.name)
    return saved


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    ap.add_argument("--remote-images", action="store_true")
    args = ap.parse_args()
    dest = Path(args.out)
    raw = sys.stdin.buffer.read()
    msg = email.message_from_bytes(raw, policy=email.policy.compat32)
    subject = decode_str(msg.get("Subject", ""))
    prefix = datetime.now().strftime("%Y%m%d_%H%M%S") + "_" + safe_filename(subject or "Mail", 50)
    files = []
    pdf = dest / f"{prefix}.pdf"
    if convert_html_to_pdf(build_email_html(msg, args.remote_images), pdf):
        files.append(pdf.name)
    files.extend(extract_attachments(msg, dest, prefix))
    json.dump({"subject": subject, "messageId": decode_str(msg.get("Message-ID", "")).strip(), "files": files}, sys.stdout)
    return 0 if files else 1


if __name__ == "__main__":
    sys.exit(main())
