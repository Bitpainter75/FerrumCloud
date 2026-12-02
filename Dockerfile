# Drei Stufen: Frontend bauen, Go-Programm mit eingebautem Frontend bauen, schlankes Abbild.
FROM docker.io/library/node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
# Das fertige Handbuch (im Repository gebaut) kopiert der Bau nach dist/help, siehe vite.config.js.
COPY handbook/site/ /src/handbook/site/
RUN npm run build

# Umwandlung der Tabellen zwischen XLSX und dem internen Format des Editors (docker/sheetconv,
# statisch gegen musl gebaut). Die Fassung der Bibliothek ist in Cargo.toml und Cargo.lock fest.
FROM docker.io/library/rust:1-alpine3.22 AS sheetconv
WORKDIR /src
COPY docker/sheetconv/ ./
RUN cargo build --release --locked && cp target/release/sheetconv /sheetconv

FROM docker.io/library/golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/ferrumcloud ./cmd/ferrumcloud

# Alpine statt eines leeren Abbilds: FerrumCloud ruft externe Werkzeuge auf, und die kommen als
# Pakete von Alpine dazu. poppler-utils: Text und Vorschau aus PDF. ocrmypdf mit Tesseract für
# Deutsch und Englisch: Texterkennung für Dokumente aus den Eingängen. weasyprint mit Python und
# Schriften: Mails als PDF (docker/mail2pdf.py, Umwandlung aus mail-pdf-bridge).
# borgbackup mit openssh-client: Abschnitt Backup (Sicherungen auf SSH-Ziele oder lokal).
# qpdf, py3-pikepdf und py3-img2pdf: PDF-Editor (docker/pdfkit.py); pikepdf und img2pdf bringt
# ocrmypdf ohnehin mit, sie stehen hier, damit der Editor nicht von dessen Abhängigkeiten abhängt.
# ffmpeg (mit ffprobe): Musik; Angaben und Cover lesen, Formate umwandeln, die der Browser nicht
# spielt. Läuft wie alle Werkzeuge als eigenes Programm.
# libjpeg-turbo-utils (jpegtran): Fotos im Betrachter verlustfrei drehen und zuschneiden.
# heif-thumbnailer (libheif mit libde265 und libaom): Vorschaubilder von HEIC, HEIF und AVIF;
# ffmpeg liefert dazu Standbilder als Vorschaubilder von Videos.
# rclone: Ordner der Ablage per SFTP auf einen Webserver übertragen (Modul deploy); ssh-keyscan
# aus openssh-client holt dafür den Host-Schlüssel.
FROM docker.io/library/alpine:3.22
RUN apk add --no-cache ca-certificates tzdata poppler-utils su-exec \
        ocrmypdf tesseract-ocr tesseract-ocr-data-deu tesseract-ocr-data-eng \
        python3 weasyprint font-dejavu font-noto \
        borgbackup openssh-client-default qpdf py3-pikepdf py3-img2pdf ffmpeg rclone libjpeg-turbo-utils heif-thumbnailer \
    && mkdir /data
COPY --from=build /out/ferrumcloud /usr/local/bin/ferrumcloud
COPY --from=sheetconv /sheetconv /usr/local/bin/sheetconv
COPY docker/entrypoint.sh /entrypoint.sh
COPY docker/mail2pdf.py /usr/local/lib/ferrumcloud/mail2pdf.py
COPY docker/pdfkit.py /usr/local/lib/ferrumcloud/pdfkit.py
# Benutzer und Gruppe, als die FerrumCloud läuft; auf einem Synology die Nummern des Kontos, dem
# die Freigaben gehören (siehe docker/entrypoint.sh).
# TZ: Zeitzone für Zeitstempel in Dateinamen (etwa beim Mailabruf) und für Zeitpläne; ohne sie
# rechnet der Container in UTC.
ENV FERRUMCLOUD_LISTEN=:8080 \
    FERRUMCLOUD_DATA=/data \
    PUID=1000 \
    PGID=1000 \
    TZ=Europe/Berlin
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8080/api/health || exit 1
ENTRYPOINT ["/entrypoint.sh"]
