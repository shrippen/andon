# Andon: Entscheidungen

Dauerhafte Entscheidungen und ihre Gründe. Pläne und Stand: Issues auf Gitea. Aufbau: [`ARCHITECTURE.md`](ARCHITECTURE.md), Begriffe: [`CONCEPTS.md`](CONCEPTS.md).

## Grundlagen

| Thema | Entscheidung |
|---|---|
| Eigene App statt Dashy, Homepage, Glance | Hinweise, Mehrbenutzerbetrieb mit Rechten je Kachel und Editor je Bereich tragen die Startseiten-Tools nicht |
| Benutzerzahl | 1–10: SQLite im WAL-Modus, kein PostgreSQL |
| Quelle der Wahrheit | die Datenbank; YAML nur für Import, Export und Erstbefüllung (`seed.yml`) |
| Schreiben in Dienste | nur auf Auftrag des Nutzers; Werkbänke schreiben nach Prüfen und OK gegen frische Daten; der Orte-Abgleich löscht nie über Systeme hinweg. Ausnahme Homelable: Der Job zeichnet die abgeleitete Ansicht selbst nach und löscht dort, was nicht mehr in der Doku steht |
| Nicht-Ziele | kein Ersatz der Fach-UIs, keine Mandanten auf Instanzebene, keine Theme-Galerie, keine Steuerberatung (Hinweise mit einstellbaren Werten) |
| Steuerstatus | freiberuflich, umsatzsteuerpflichtig: keine Kleinunternehmerregel, keine Gewerbesteuer |
| Versionen | unterstützt wird die aktuelle Version eines Dienstes (Kimai 2, Invoice Ninja v5 self-hosted); Kimai-Abwesenheiten über das Holiday-Bundle |
| Sprache | Deutsch und Englisch je Benutzer; Hinweise speichern Schlüssel und Parameter |
| Benachrichtigungen | alle Kanäle über Apprise, E-Mail über den vorhandenen SMTP-Server |

## Anmeldung

- Eigene Anmeldung; der Reverse Proxy macht nur TLS, keine Header-Anmeldung.
- Das erste Konto braucht den Einrichtungscode aus dem Log.
- authentik (OIDC, Redirect `BASE_URL/auth/oidc/callback`) ist ein zusätzlicher Weg; im Modus „nur authentik“ melden sich lokal unter `/login` nur Konten an, die als Notzugang markiert sind. Ohne markiertes Konto sperrt ein Ausfall von authentik aus. Gruppen bestimmen nur beim Anlegen Rolle und Teams, spätere Anmeldungen überschreiben nichts.
- Instanz-Admins sehen keine persönlichen Bereiche anderer, es gibt kein „Anmelden als“.

## Daten

- Andon sammelt keine Rohdaten (07.10.2026). Verlauf liefern die Dienste oder ein Sammler (Home Assistant, InfluxDB, Prometheus); Andon speichert nur Auswertungen (ein Wert je Kennzahl und Tag in `samples`). Ausnahmen, weil die Quelle keinen oder nur einen kurzen Verlauf hat: kürzeste USV-Laufzeit je Tag (`Readings.Low`) und Tagessummen je Lauf (`Readings.Count`) für Uptime-Kuma-Monitore, Tailscale-Geräte und Last aus Glances. Außerdem Stromverbrauch (jede Messung mit dem Preis ihrer Stunde) und ruhige Stunden (Auswertung über mehrere Dienste). Neue Ausnahmen nur mit Begründung.
- Dawarich: gespeichert werden nur Aggregate; Rohpunkte liest Andon nur für die Karte. Ausnahme: Das Lernmodell behält von Hand zugeordnete Fahrten mit Zeit und grobem Start und Ziel. Außerhalb persönlicher Bereiche nur als Vorlage, fest nur nach Freigabe durch den Instanz-Admin. Hinweise `geo.*` gehen nie an eine KI; andere: #286.
- PV über Home Assistant (07.10.2026): kein SMA-Wissen in Andon.

## Oberfläche

- Kante als unveränderte Kopie (`tools/sync-design.sh`); was fehlt, kommt zuerst nach Kante. Nur Theme-Tokens, mitgeliefert nur das Theme Kante.
- Eigenes CSS und Schriften nur für Instanz-Admins; die CSP verhindert Nachladen von außen.
- Lernmodelle schlagen nur vor (03.11.2026): sie füllen, haken, sortieren und entscheiden nichts.

## Nicht gebaut, entfernt

- Claude-Abo-Kontingente (15.10.2026): die Abfrage des undokumentierten `api/oauth/usage` mit einem Login-Token hat vermutlich das Anthropic-Konto sperren lassen. Anthropic-Daten nur über die dokumentierte Admin-API.
- Mistral (nur undokumentierter Endpunkt), Groq (keine Verbrauchs-API).
- ELSTER/ERiC für die Zusammenfassende Meldung; Auslagen vom Privatkonto.
- Direkte SMA-Treiber und Sunny Portal (`research/sunny-portal.md`).
- Dashy-Funktionen (25.09.2026): Overlay, Arbeitsbereich- und Minimal-Ansicht, Unterseiten per URL, Bangs, Suchmaschinen-Liste, URL direkt öffnen, Ausblenden-aber-findbar, Suchziel, Prüfintervall je Link, Öffnen-Ziele beim Import melden.
- Ausbau (25.09.2026): Hell/dunkel nach Uhrzeit, öffentliche Statusseite, Fragen an die eigenen Daten (später als experimentelles „Frag Andon“, nur lesend), Prometheus-Metriken von Andon, Frigate.
- `system.version_drift` (die Versionstabelle kennt eine Version je Dienst und Bereich, nicht je Host), „Wichtigster Hinweis groß“ (deckt die Wandampel ab), Seite „Seit gestern“ (deckt die Begrüßung ab).

## Schnittstelle zu Hansei

Andon erkennt, wo IT-Doku (Obsidian) und Compose-Repos auseinanderlaufen; in den Vault schreibt nur Hansei nach Freigabe.

| | liest | schreibt |
|---|---|---|
| Hansei | Vault, Befunde (`/api/docs`) | Obsidian (nach Freigabe im Diff); seinen Stand an Andon (Webhook) |
| Andon | Vault-Frontmatter, Compose-Repos, Komodo | Hinweise; Homelable (abgeleitete Ansicht) |
| Homelable | nur, was Andon schickt | nichts |

- Zuordnung Stack ↔ Notiz über das Feld `Compose`, nicht über Namen (Namen weichen ab).
- `GET /api/docs?token=…` (Lese-Token) → `{"complete": bool, "findings": [{"id", "rule", "host", "stack", "note", "path", "link", "note_url", "compose", "services": [{"name", "image", "ports"}]}]}`. `complete: false`: Stacks oder Notizen nicht vollständig gelesen, ein fehlender Befund ist keine Erledigung.
- IDs: `docs.missing:<host>/<stack>`, `docs.orphan:<Notizpfad>`, `docs.deprecated_live:<host>/<stack>`, `docs.not_deployed:<host>/<stack>` (mit Compose-Auszug), `docs.deployed_unknown:<host>/<stack>` (ohne `compose`; `services` sind die Images, die Komodo betreibt), `docs.drift:<Notizpfad>` mit `changes: [{"field", "old", "new", "from"}]` (`field`: `URL`, `externe Ports` oder `Image`; `from`: `compose` oder `komodo`).
- `POST <Webhook-Adresse der Verbindung Hansei>` mit `{"state": {"review", "feedback", "done", "conformity" (0..1), "claimed": [IDs]}}` ersetzt den letzten Stand (höchstens 60 Aufrufe je Minute, Körper bis 128 KiB). Nach jeder Änderung und beim Start senden. Hinweise zu `claimed` warten.
