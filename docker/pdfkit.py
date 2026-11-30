#!/usr/bin/env python3
# pdfkit.py: Seiten-Werkzeuge für den PDF-Editor von FerrumCloud (pikepdf, MPL-2.0).
#
# FerrumCloud ruft das Programm ohne Shell auf (python3 -I pdfkit.py), übergibt die Quelldateien
# als schon geöffnete Dateideskriptoren (Quelle i ist /proc/self/fd/<3+i>) und die Anweisung als
# JSON auf stdin. Das Programm öffnet nie einen Pfad aus der Anweisung und lädt nichts aus dem Netz.
#
# Aufrufe:
#   --check          prüft, ob pikepdf und img2pdf da sind (Rückgabe 0)
#   op "info"        Seitengrößen (so wie angezeigt, in Punkt) und Metadaten als JSON auf stdout
#   op "build"       baut eine neue PDF aus Seiten beliebiger Quellen und schreibt sie auf stdout
#
# Fehler: Rückgabe 2 und eine Zeile {"error": "..."} auf stderr.

import io
import json
import sys

FD_BASE = 3
MAX_PAGES = 2000
MAX_IMAGE_PIXELS = 120_000_000


def fail(code):
    sys.stderr.write(json.dumps({"error": code}) + "\n")
    sys.exit(2)


def fd_path(i):
    return "/proc/self/fd/%d" % (FD_BASE + i)


def num(v):
    return float(v)


def box_of(page):
    # Sichtbarer Kasten der Seite: CropBox, sonst MediaBox, als (x0, y0, x1, y1) mit x0 < x1.
    obj = page.obj
    b = obj.get("/CropBox") or obj.get("/MediaBox") or page.mediabox
    x0, y0, x1, y1 = (num(v) for v in b)
    return min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1)


def rotation_of(page):
    r = page.obj.get("/Rotate", 0)
    try:
        return int(r) % 360
    except (TypeError, ValueError):
        return 0


def info(sources):
    import pikepdf

    pdf = pikepdf.open(fd_path(0))
    pages = []
    for page in pdf.pages:
        x0, y0, x1, y1 = box_of(page)
        w, h = x1 - x0, y1 - y0
        if rotation_of(page) in (90, 270):
            w, h = h, w
        pages.append({"w": round(w, 2), "h": round(h, 2)})
    di = pdf.docinfo
    meta = {}
    for key, name in (("title", "/Title"), ("author", "/Author"), ("subject", "/Subject"), ("keywords", "/Keywords")):
        v = di.get(name)
        meta[key] = str(v) if v is not None else ""
    json.dump({"pages": pages, "meta": meta}, sys.stdout)


def image_pdf(i):
    # Ein Bild wird zu einer Seite: img2pdf bettet JPEG und PNG verlustfrei ein; was es nicht
    # nimmt (Alphakanal, WebP, ...), geht vorher über Pillow nach PNG ohne Alpha.
    import img2pdf
    import pikepdf
    from PIL import Image

    Image.MAX_IMAGE_PIXELS = MAX_IMAGE_PIXELS
    with open(fd_path(i), "rb") as f:
        data = f.read()
    try:
        out = img2pdf.convert(data, rotation=img2pdf.Rotation.ifvalid)
    except Exception:
        try:
            img = Image.open(io.BytesIO(data))
            img.load()
        except Exception:
            fail("bad_image")
        if img.mode not in ("RGB", "L"):
            bg = Image.new("RGB", img.size, (255, 255, 255))
            rgba = img.convert("RGBA")
            bg.paste(rgba, mask=rgba.split()[-1])
            img = bg
        buf = io.BytesIO()
        img.save(buf, format="PNG")
        out = img2pdf.convert(buf.getvalue())
    return pikepdf.open(io.BytesIO(out))


def display_to_unrotated(u, v, r):
    # Anteile (u, v) im angezeigten Bild (oben links 0, 0) in Anteile (s, t) der Seite ohne ihre
    # eigene Drehung. /Rotate dreht im Uhrzeigersinn.
    if r == 90:
        return v, 1 - u
    if r == 180:
        return 1 - u, 1 - v
    if r == 270:
        return 1 - v, u
    return u, v


def apply_crop(page, crop):
    import pikepdf

    x0, y0, x1, y1 = box_of(page)
    w, h = x1 - x0, y1 - y0
    r = rotation_of(page)
    pts = []
    for u, v in ((crop["x0"], crop["y0"]), (crop["x1"], crop["y1"])):
        s, t = display_to_unrotated(u, v, r)
        pts.append((x0 + s * w, y1 - t * h))
    nx0, nx1 = sorted((pts[0][0], pts[1][0]))
    ny0, ny1 = sorted((pts[0][1], pts[1][1]))
    arr = pikepdf.Array([round(nx0, 3), round(ny0, 3), round(nx1, 3), round(ny1, 3)])
    # MediaBox UND CropBox: manche Programme (auch pdftoppm ohne -cropbox) beachten nur die
    # MediaBox. Die übrigen Kästen könnten sonst außerhalb liegen und stören.
    page.obj.MediaBox = arr
    page.obj.CropBox = pikepdf.Array(list(arr))
    for k in ("/TrimBox", "/BleedBox", "/ArtBox"):
        if k in page.obj:
            del page.obj[k]


def set_meta(pdf, meta):
    fields = (("title", "/Title", "dc:title"), ("author", "/Author", "dc:creator"),
              ("subject", "/Subject", "dc:description"), ("keywords", "/Keywords", "pdf:Keywords"))
    with pdf.open_metadata(set_pikepdf_as_editor=False) as xmp:
        for key, info_key, xmp_key in fields:
            value = (meta.get(key) or "").strip()
            if value:
                xmp[xmp_key] = [value] if xmp_key == "dc:creator" else value
            elif xmp_key in xmp:
                del xmp[xmp_key]
    for key, info_key, _ in fields:
        value = (meta.get(key) or "").strip()
        if value:
            pdf.docinfo[info_key] = value
        elif info_key in pdf.docinfo:
            del pdf.docinfo[info_key]


def build(req):
    import pikepdf

    sources = req.get("sources") or []
    specs = req.get("pages") or []
    if not specs or len(specs) > MAX_PAGES:
        fail("bad_pages")
    opened = []
    for i, s in enumerate(sources):
        if s.get("kind") == "image":
            opened.append(image_pdf(i))
        else:
            try:
                opened.append(pikepdf.open(fd_path(i)))
            except Exception:
                fail("bad_pdf")

    out = pikepdf.new()
    # Erster Durchgang: alle Seiten unverändert anhängen. Eine Seite, die schon einmal vorkam
    # (duplizieren, Hälften), wird als flache Kopie ihres Seitenobjekts angehängt; Inhalt und
    # Ressourcen teilen sich beide, die Datei wächst kaum.
    first = {}
    for spec in specs:
        blank = spec.get("blank")
        if blank:
            w, h = num(blank["w"]), num(blank["h"])
            out.add_blank_page(page_size=(w, h))
            continue
        src, n = int(spec["src"]), int(spec["n"])
        if src < 0 or src >= len(opened):
            fail("bad_source")
        pdf = opened[src]
        if n < 1 or n > len(pdf.pages):
            fail("bad_page")
        key = (src, n)
        if key not in first:
            out.pages.append(pdf.pages[n - 1])
            first[key] = len(out.pages) - 1
        else:
            base = out.pages[first[key]].obj
            copy = pikepdf.Dictionary({k: base[k] for k in base.keys() if k != "/Parent"})
            out.pages.append(pikepdf.Page(out.make_indirect(copy)))

    # Zweiter Durchgang: Zuschnitt (bezogen auf die Seite, wie sie bisher angezeigt wurde), dann
    # Drehung relativ zur bisherigen Lage.
    for page, spec in zip(out.pages, specs):
        crop = spec.get("crop")
        if crop and not spec.get("blank"):
            apply_crop(page, crop)
        rot = int(spec.get("rotate") or 0)
        if rot:
            page.rotate(rot, relative=True)

    meta = req.get("meta")
    if meta is not None:
        set_meta(out, meta)
    else:
        keep = req.get("keepMetaFrom")
        if isinstance(keep, int) and 0 <= keep < len(opened):
            for k in ("/Title", "/Author", "/Subject", "/Keywords", "/CreationDate"):
                v = opened[keep].docinfo.get(k)
                if v is not None:
                    out.docinfo[k] = str(v)

    buf = io.BytesIO()
    out.save(buf)
    sys.stdout.buffer.write(buf.getvalue())


def main():
    if "--check" in sys.argv:
        import img2pdf  # noqa: F401
        import pikepdf  # noqa: F401
        return
    try:
        req = json.loads(sys.stdin.read() or "{}")
    except ValueError:
        fail("bad_request")
    op = req.get("op")
    try:
        if op == "info":
            info(req.get("sources") or [])
        elif op == "build":
            build(req)
        else:
            fail("bad_request")
    except SystemExit:
        raise
    except Exception as exc:  # pikepdf meldet kaputte Dateien als Ausnahme
        sys.stderr.write(json.dumps({"error": "pdf_failed", "detail": str(exc)[:300]}) + "\n")
        sys.exit(2)


if __name__ == "__main__":
    main()
