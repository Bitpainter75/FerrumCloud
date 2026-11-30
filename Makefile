# Bauen und Prüfen von FerrumCloud. Die Versionsnummer steht nur in der Datei VERSION.
VERSION := $(shell cat VERSION)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all web build test test-go test-web run dev image backup clean handbook handbook-shots

all: build

web/node_modules: web/package.json web/package-lock.json
	cd web && npm ci
	touch web/node_modules

web: web/node_modules
	cd web && npm run build

build: web
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/ferrumcloud ./cmd/ferrumcloud

test: test-go test-web

test-go:
	go vet ./...
	go test -race ./...

test-web: web/node_modules
	cd web && npm test

# Server mit eingebautem Frontend, Daten unter ./data. Während der Entwicklung auf allen
# Schnittstellen erreichbar (auch vom Handy im Heimnetz); später wieder auf 127.0.0.1 stellen.
# Lokal ohne Container: die Hilfsskripte liegen im Repository statt unter /usr/local/lib.
run: build
	FERRUMCLOUD_MAIL2PDF=$(CURDIR)/docker/mail2pdf.py FERRUMCLOUD_PDFKIT=$(CURDIR)/docker/pdfkit.py \
		./bin/ferrumcloud -listen 0.0.0.0:8080 -data ./data

# Zum Entwickeln: Go-Server in einem Terminal (make run), Vite mit Neuladen im zweiten.
dev: web/node_modules
	cd web && npm run dev

image:
	podman build --build-arg VERSION=$(VERSION) -t ghcr.io/bitpainter75/ferrumcloud:$(VERSION) -t ghcr.io/bitpainter75/ferrumcloud:latest .

# Benutzerhandbuch (Deutsch und Englisch) nach handbook/site bauen.
handbook: web/node_modules
	node handbook/build.mjs

# Screenshots des Handbuchs neu erzeugen: frischer Wegwerf-Server mit Demodaten, nie ./data.
handbook-shots: build
	NO_BUILD=1 handbook/screenshots/run.sh

# Repo sichern über ein lokales Skript (nicht im Repository), falls vorhanden.
backup:
	@test -x ./scripts/backup-repo.sh || { echo "scripts/backup-repo.sh fehlt" >&2; exit 1; }
	./scripts/backup-repo.sh

clean:
	rm -rf bin
	find web/dist -mindepth 1 ! -name .gitkeep -delete
