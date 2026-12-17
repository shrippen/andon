# Code-Audit andon, 17.12.2026, Stand ff9c39b7

## Urteil
Andon bleibt wartbar, weder besser noch schlechter als beim letzten Audit. Die acht PRs seither haben keinen der zehn alten Funde behoben und keinen Eintrag zur Bestandsliste hinzugefügt. Teuer sind weiter die Wiederholungen: Rechteprüfung, Werkbänke und kleine Hilfen stehen mehrfach im Code, und eine Korrektur muss jede Kopie finden. Zwei Agenten haben je einen Teil geprüft; der Bericht führt ihre Funde zusammen.

## Kennzahlen
| | letztes Audit | jetzt |
|---|---|---|
| Quelldateien | 1253 | 1256 |
| Einträge in der Bestandsliste | 224 | 224 (einer kann entfallen: `household.go`) |
| größte Datei (Zeilen) | 3528 | 3528 (`andon.js`); Go 1422 (`internal/widgets/detail_homelab.go`) |
| längste Funktion (Zeilen) | 3527 | 3527 (das ganze Hauptskript); Go 380 (`load` in `internal/services/widgetlib/display.go`) |

## Funde
### 1. Die Prüfung „Darf dieser Benutzer an diese Verbindung?“ ist 13-mal ausgeschrieben (neu)
Wer eine Verbindung ansieht oder ändert, durchläuft fast immer dieselben Schritte: Verbindung laden, „gibt es nicht“ melden, Recht ermitteln, Recht vergleichen. Dieser Block steht 13-mal in vier Dateien desselben Pakets. Daneben gibt es schon drei Hilfsfunktionen für verschiedene Rechte („verwalten“, „benutzen“, je nach Zugangsart), und eine der 13 Stellen ist selbst eine zweite Hilfe für „verwalten“ (`movable`). Wer eine neue Aktion baut, muss den Block richtig abschreiben; fehlt der Vergleich, ist die Aktion für jeden offen. Wer die Rechteregel ändert, muss alle Stellen finden.

Vorschlag: eine Funktion, die Verbindung und verlangtes Recht entgegennimmt, statt der drei Hilfen, und alle Stellen darauf umstellen.

Aufwand klein bis mittel. Risiko gering: Das Paket hat Tests zu Rechten, Umzug und Übernahme. Zwei Stellen weichen ab: Löschen und neue Webhook-Adresse melden bei fehlender Verbindung Erfolg statt „gibt es nicht“ (`connections.go:508`, `:533`); das muss beim Umstellen bleiben oder bewusst geändert werden.

Beleg: `internal/services/connections/connections.go:219`, `:357`, `:481`, `:508`, `:533`, `:588`, `:670`, `:738`; `internal/services/connections/health.go:125`, `:153`; `internal/services/connections/signin.go:110`, `:170`; `internal/services/connections/move.go:90`; vorhandene Hilfen `internal/services/connections/adopt.go:90`, `internal/services/connections/caps.go:92`, `internal/services/connections/signin.go:43`.

### 2. Die Namen der gespeicherten Instanzeinstellungen stehen doppelt, teils als bloßer Text (alter Fund 1, offen)
Vier Namen („security“, „oidc“, „registration“, „dawarich_shared“) sind an je zwei Stellen von Hand geschrieben. Wer einen nur an einer Stelle umbenennt, liest an der anderen still einen leeren Wert. Zwei davon steuern die Anmeldung: ob nur die zentrale Anmeldung erlaubt ist und ob Admins einen zweiten Faktor brauchen. Beide Vorgaben wären dann ohne Meldung aus.

Vorschlag: jeden Namen einmal festlegen und überall benutzen.

Aufwand klein. Risiko gering, Tests vorhanden.

Beleg: `internal/services/auth/auth.go:291` und `internal/services/oidc/oidc.go:40`; `internal/services/auth/auth.go:767` und `internal/services/system/system.go:41`; `internal/services/admin/admin.go:35` und `internal/services/system/system.go:42`; `internal/services/connections/connections.go:40` und `internal/services/system/system.go:43`.

### 3. Der Schlüssel für die KI-Funktionen liegt in zwei eigenen Kopien, die von Hand nachgezogen werden (neu)
Es gibt eine zentrale Stelle für die gerade gültigen Servereinstellungen. Die Wochenzusammenfassung und die KI-Hilfe halten den Schlüssel trotzdem je in einer eigenen Kopie, und der Mailversand hält eine Kopie aller Einstellungen. Speichert ein Admin die Einstellungen, muss eine Funktion alle drei einzeln benachrichtigen. Ein neuer Dienst, der dort vergessen wird, arbeitet bis zum Neustart mit alten Werten. Die beiden Schlüsselkopien sind außerdem nicht gegen gleichzeitiges Lesen und Schreiben geschützt, die Mailkopie schon.

Vorschlag: die drei Dienste lesen die zentrale Stelle, die Kopien entfallen.

Aufwand klein. Risiko gering, alle drei haben Tests; diese setzen den Schlüssel dann anders.

Beleg: `internal/services/summary/summary.go:26`, `:32`; `internal/services/assist/assist.go:48`, `:54`; `internal/services/mail/mail.go:58`–`64`; `internal/services/system/server.go:162`–`165`; zentrale Stelle `internal/settings/fields.go:165`.

### 4. Geschäftliche Einstellungen des Bereichs werden an mehreren Stellen einzeln gelesen und gerechnet (neu)
Der Einkommensteuersatz von 30 %, der ohne Eingabe gilt, steht viermal im Code: in den Regeln, in den Kacheln, beim Speichern und im Formular. Der interne Stundensatz (feste Kosten geteilt durch 21 × 8 Stunden) wird zweimal berechnet; ein Kommentar sagt selbst, die eine Stelle spiegele die andere. Auch die Liste der Kunden, deren Zeit nie abgerechnet wird, liest der Code zweimal gleich aus. Ändert jemand nur eine Stelle, nennt der Hinweis einen anderen Betrag als die Kachel, ohne Fehlermeldung. Für Heimlabor und Reisen gibt es das gute Muster schon: eine Funktion, die alle Werte mit ihren Vorgaben liefert.

Vorschlag: Für Steuer, Kosten, Ziele und Abrechnung je eine solche Funktion in `metrics` anlegen und überall benutzen.

Aufwand klein bis mittel. Risiko gering: Die Regelseite hat Tests, für die Kachelseite kommt ein kurzer Test dazu.

Beleg: Steuersatz `internal/rules/crossfin.go:28`, `internal/widgets/insight.go:20`, `internal/web/routes_spaces.go:20`, `internal/web/templates/spaces.html:62`; Stundensatz `internal/rules/crossfin.go:33`, `internal/widgets/crossfin.go:186`; interne Kunden `internal/widgets/catalog.go:341`, `internal/services/billing/billing.go:166`; Vorbild `internal/metrics/costs.go:49`, `internal/metrics/travelstats.go:38`.

### 5. „Kein Recht“ und „gibt es nicht“ haben zehn und neun eigene Fassungen (neu)
Zehn Dienste legen für „kein Recht“ einen eigenen Fehler an, neun für „gibt es nicht“. Andere benutzen den gemeinsamen, den es für beide schon gibt. Damit die Oberfläche richtig antwortet, führt sie eine Liste aller Fassungen von Hand. Die Liste hat schon Lücken: „Kein Recht“ aus dem Lernmodell fehlt, ebenso „gibt es nicht“ aus Verbund und Schreibprotokoll. Beim Verbund fangen drei Seiten den Fehler deshalb einzeln ab. Ein neuer Dienst mit eigener Fassung antwortet falsch, bis jemand die Liste ergänzt.

Vorschlag: überall die zwei gemeinsamen Fehler verwenden; eigene Texte bleiben nur, wo sie etwas anderes sagen.

Aufwand klein bis mittel. Risiko gering, es gibt einen Test zu den Rechten in der Oberfläche.

Beleg: gemeinsam `internal/services/access/access.go:40`, `internal/services/util/util.go:65`; eigene z. B. `internal/services/system/system.go:59`, `internal/services/admin/admin.go:27`, `internal/services/teams/teams.go:24`, `internal/services/hints/hints.go:37`, `internal/services/learn/learn.go:49`, `internal/services/verbund/verbund.go:34`, `internal/services/journal/journal.go:72`; Liste `internal/web/errors.go:80`–`83`; Einzelbehandlung `internal/web/routes_verbund.go:62`.

### 6. Code, den nichts aufruft, und Reste in Texten und Gestaltung (neu)
**Dienste, Datenbank, Start.** Fünf Funktionen ruft niemand auf, auch kein Test; eine davon behauptet im Kommentar, der Verbindungstest zu sein. Drei weitere benutzt nur noch ein Test: Dieser prüft dann einen Weg, den das Programm nicht geht. Außerdem liegen fünf Dateien aus einem alten Testlauf (zwischengespeicherte Symbole) im Repo und damit auch im Quellarchiv. Wer das Repo liest, hält all das für benutzt.

Vorschlag: löschen und die drei Tests auf den echten Weg umstellen.

Aufwand klein. Risiko gering, der Übersetzer meldet jede noch benutzte Funktion.

Beleg ohne Aufrufer: `internal/outbound/homelable.go:49`, `internal/repos/content/boards.go:170`, `internal/repos/content/content.go:429`, `internal/repos/content/content.go:507`, `internal/services/connections/connections.go:642`. Nur im Test: `internal/services/widgetlib/widgetlib.go:295`, `internal/services/receipts/worklist.go:271`, `internal/repos/users/users.go:192`. Testreste: `internal/services/porting/cache/`.

**Oberfläche, Texte.** Ein Werkzeug, das vom Programmstart aus alle Aufrufe verfolgt, findet 19 Funktionen, die das Programm nie erreicht. Vier liegen in Oberfläche und Auswertungen, zwei davon benutzen nur noch Tests. Dazu kommen zwei Hilfen für Seitenvorlagen, die keine Vorlage aufruft, rund 20 Texte in beiden Sprachen ohne Verwendung und sechs Gestaltungsregeln für Elemente, die es nicht mehr gibt. Der vorhandene Test meldet fehlende Texte, aber keine überzähligen. Wer etwas ändert, pflegt und übersetzt diese Reste mit. Außerdem ist `household.go` seit PR #274 wieder unter der Grenze; ihr Eintrag in der Bestandsliste kann weg.

Vorschlag: Die Reste löschen, die Bestandsliste mit `--update` kürzen und den Texte-Test um „nicht benutzt“ ergänzen.

Aufwand klein. Risiko gering: Übersetzer und Tests melden fehlende Funktionen und Texte. Die Gestaltungsregeln prüft kein Test; in `andon.css:496` ist nur `.hint-note` tot, `.hint-more` daneben ist in Gebrauch (`internal/web/templates/hints.html:141`).

Beleg: `internal/widgets/tile.go:142`, `internal/widgets/tile.go:148`, nur in Tests `internal/metrics/vatcheck.go:547`, `internal/rules/base.go:151`; Vorlagenhilfen `internal/web/render.go:120`, `:125`; Texte z. B. `learn.was_reset`, `learn.trained`, `security.boards_only`, `conn.hygiene`, `conn.never_ok`, `share.all_users` in `internal/i18n/catalogs/de.yml` (Zeilen 8106, 8105, 2075, 1664, 1674, 1998); Gestaltung `internal/web/static/andon.css:496`, `:513`, `:553`, `:775`. Weitere: `internal/caps/caps.go:246`, `internal/caps/categories.go:48`, `internal/caps/declared.go:126`, `internal/outbound/homelable.go:49`, `internal/outbound/mail.go:79`, `internal/outbound/snipe.go:60`, `internal/progress/progress.go:55`, `internal/repos/content/boards.go:170`, `internal/repos/content/content.go:429`, `internal/repos/content/content.go:507`, `internal/repos/users/users.go:192`, `internal/services/auth/auth.go:147`, `internal/services/connections/connections.go:642`, `internal/services/receipts/worklist.go:271`, `internal/services/widgetlib/widgetlib.go:295`. Davon benutzen Tests noch `Holders`, `TakeOutbox`, `SnipeAssetDelete`, `UpdateTOTPSecret`, `ResetThrottle`, `ScansFor`, `widgetlib.Delete`, `progress.Get`, `AllCategories` und `Order`.

### 7. Die Werkbänke haben Laden, Schreiben und Seitenablauf kopiert (alter Fund 9, offen, erweitert)
**Dienste.** Eine Werkbank ist eine Seite, auf der man Änderungen prüft und dann in einen Dienst schreibt. Das Laden (Verbund wählen, letzte Auswahl lesen) steht zwölfmal fast gleich da, die Regel „frische Daten, sonst die zwischengespeicherten“ 13-mal.

Neu gesehen: Auch der Ablauf beim Schreiben ist kopiert. Er lädt frisch, prüft das Schreibrecht, sperrt die Demo, holt den Zugang, schreibt, verwirft alte Daten, merkt die Auswahl und räumt den Entwurf auf. Das steht in acht Werkbänken fast wortgleich und in drei weiteren abgewandelt. Darin stecken die Sicherungen vor dem Schreiben in fremde Dienste. Eine zusätzliche Sicherung müsste man an elf Stellen einbauen.

Vorschlag: Laden und Schreiben je einmal ins gemeinsame Paket `workbench` legen; jede Werkbank liefert nur noch ihre Besonderheiten. Die Fehlerbegründung, die elf Werkbänke unverändert durchreichen, bekommt dort eine Standardfassung.

Aufwand mittel. Risiko mittel: Jede Werkbank hat Tests, aber es geht um Schreibzugriffe; deshalb zuerst eine Werkbank umstellen.

Beleg Schreiben: `internal/services/dunning/dunning.go:231`, `internal/services/purchases/purchases.go:216`, `internal/services/vendors/vendors.go:173`, `internal/services/euer/euer.go:222`, `internal/services/categorize/categorize.go:184`, `internal/services/vatcheck/write.go:462`, `internal/services/feeds/feeds.go:199`, `internal/services/week/week.go:355`; abgewandelt `internal/services/updates/updates.go:222`, `internal/services/inventory/inventory.go:280`, `internal/services/subs/subs.go:261`. Beleg Laden: `internal/services/feeds/feeds.go:97`, `internal/services/vendors/vendors.go:90`, `internal/services/dunning/dunning.go:123`, `internal/services/purchases/purchases.go:121`.

**Seiten.** Eine Werkbank zeigt Vorschläge, lässt sie prüfen und schreibt sie dann in einen Dienst. Öffnen, Prüfen, Schreiben und der Rückweg mit „3 erledigt, 1 fehlgeschlagen“ stehen für Kategorien, Mahnungen, Feeds, Inventar, Anschaffungen, Abos, Updates und Lieferanten je einmal im Code. Meist unterscheiden sich nur der Name und die Adresse. Die kleine Schleife, die die Rückadresse baut, gibt es elfmal. Für die Meldung nach dem Schreiben gibt es schon eine gemeinsame Hilfe, aber nur die Mehrwertsteuer-Werkbank benutzt sie. Wer die Meldung ändern will, etwa um „übersprungen“ auch hier zu zeigen, muss jede Seite einzeln anfassen. Eine neue Werkbank beginnt mit einer weiteren Kopie.

Vorschlag: Rückadresse, Meldung und das Lesen der Meldung je einmal in `bench.go` ablegen und alle Werkbänke darauf umstellen.

Aufwand mittel (rund zehn Dateien, je wenige Zeilen). Risiko mittel: Tests prüfen das Öffnen der Seiten. Für das Absenden fand ich nur bei Belegen und Mehrwertsteuer einen Web-Test; für die acht kommt er zuerst.

Beleg: `internal/web/routes_categorize.go:23`–`:69`, `internal/web/routes_feeds.go:23`–`:69`, `internal/web/routes_vendors.go:23`–`:69`, `internal/web/routes_dunning.go:26`, `internal/web/routes_inventory.go:23`, `internal/web/routes_purchases.go:24`, `internal/web/routes_subs.go:24`, `internal/web/routes_updates.go:25`; gleiche Schleife in `internal/web/routes_euer.go:43`, `internal/web/routes_vat.go:62`, `internal/web/routes_week.go:42`; vorhandene Hilfe `internal/web/bench.go:82`.

### 8. Zwei Dienste umgehen die Datenbankschicht, und die automatische Schichtprüfung sieht weder das noch die unteren Schichten (alte Funde 4 und 5, offen)
Das Umbenennen eines Teams und das Ändern eines Freigaberechts schreiben ihren Datenbankbefehl selbst. Wer die Tabellen ändert, findet diese Stellen in der Datenbankschicht nicht. Die Schichtprüfung kennt nur die fünf oberen Schichten. Greift eine untere nach oben, meldet es niemand; das Schreiben an Homelable benutzt so bereits Typen aus den Auswertungen. `ARCHITECTURE.md` sagt im Abschnitt „Layers“ trotzdem, der Test beweise die Regeln für jede Schicht, und nennt die Lücke erst unter den Abweichungen.

Vorschlag: beide Befehle in die Datenbankschicht verschieben, dem Test Regeln für die vier unteren Schichten geben, die eine Verbindung auflösen oder ausdrücklich erlauben.

Aufwand klein. Risiko gering, Tests vorhanden.

Beleg: `internal/services/teams/teams.go:277`, `internal/services/shares/shares.go:254`, `internal/arch/layers_test.go`, `internal/outbound/homelable.go:27`, `internal/outbound/homelable.go:56`.

### 9. Kleine Hilfen stehen mehrfach im Code: Zahlen aus Einstellungen, Werte in Hinweisen, Firmennamen (alte Funde 3 und 7, offen, erweitert)
**9a Zahlen aus Einstellungen.** Zwei der fünf Umwandlungen sind wörtlich gleich und lesen eine ganze Zahl still als 0. Die übrigen erkennen je etwas anderes. Wer eine Einstellung einbaut, muss alle vergleichen. Daneben gibt es weitere Doppel: das Nachschlagen eines Pfads in einer fremden Antwort, die Farbe zu einer Hinweisstufe und die Kurzkennung eines Hinweises.

Vorschlag: Je eine Fassung behalten, die alle Fälle kann, und die anderen durch sie ersetzen.

Aufwand klein. Risiko niedrig; ein Test der Zahlumwandlung kommt zuerst.

Beleg: `internal/widgets/start.go:69`, `internal/widgets/crossfin.go:195`, `internal/widgets/detail_parts.go:184`, `internal/widgets/thresholds.go:94`, `internal/widgets/tile.go:237`; Pfad `internal/sources/jsonapi.go:132`, `internal/widgets/more.go:376`; Farbe `internal/web/charts.go:336`, `internal/widgets/detail_overview.go:192`; Kennung `internal/metrics/week.go:129`, `internal/rules/invoices.go:79`.

**9b Werte in Hinweisen.** Die Regeln runden auf Cent und setzen Euro ein, die Kacheln nicht, die Belegprüfung lässt die Währung weg. Wer eine neue Art Wert einführt, muss alle Stellen finden. Die Anleitung in `agent.md` nennt Hilfen, die es nicht gibt, und führt damit jeden neuen Autor zur nächsten eigenen Fassung.

Vorschlag: Die Hilfen einmal in `internal/i18n` anlegen, neben dem Leser `Typed`, und alle Stellen umstellen.

Aufwand klein bis mittel. Risiko gering.

Beleg: `internal/rules/base.go:256`–`:279`, `internal/metrics/story.go:55`, `:59`, `internal/metrics/info.go:40`, `:56`, `internal/metrics/ops.go:79`–`:110`, `internal/widgets/detailbody.go:205`–`:226`, `internal/services/receipts/match.go:257`; Leser `internal/i18n/i18n.go:138`.

**9c Firmennamen.** Andon erkennt, ob „Hetzner Online GmbH“ in einer Mail derselbe Lieferant ist wie „Hetzner“ in der Buchhaltung. Dafür gibt es drei Listen der Rechtsformen (GmbH, AG …) mit verschiedenem Inhalt und mehrere Zerlegungen in Wörter. Nur der Abgleich von Buchungen schreibt Umlaute um. Für ihn ist „Müller“ gleich „MUELLER“, für den Hinweis „Rechnung nicht erfasst“ und für die Suche nach doppelten Lieferanten nicht. Wer eine Verwechslung behebt, behebt sie nur an einer Stelle. Die Umschrift der Umlaute selbst steht dreimal im Code.

Vorschlag: Eine gemeinsame Zerlegung mit einer Liste der Rechtsformen und einer Umlaut-Umschrift; die Vergleichsregeln darüber dürfen verschieden bleiben.

Aufwand mittel. Risiko mittel: Die Zusammenlegung kann Treffer verändern. Deshalb zuerst Tests, die das heutige Verhalten festhalten; jede gewollte Änderung in einen eigenen PR.

Beleg: Listen `internal/rules/invoices.go:28`, `internal/metrics/crossfin.go:185`, `internal/services/verbund/customers.go:334`; Zerlegungen `internal/rules/invoices.go:31`, `internal/metrics/crossfin.go:457`, `internal/metrics/vendormatch.go:38`, `internal/services/verbund/customers.go:357`; doppelte Lieferanten `internal/metrics/vatcheck.go:903`; Umlaute `internal/metrics/vendormatch.go:35`, `internal/metrics/itdocs_deploy.go:104`, `internal/metrics/docgraph.go:508`.

### 10. Große Dateien und Sammeldateien ohne sprechenden Namen (alter Fund 10, offen, erweitert)
**10a Dienste, Start.**
- **Kachel laden:** 380 Zeilen, 120 Verzweigungen, in der größten Datei der Dienste (991 Zeilen). Für 15 Sonderarten von Kacheln steht je ein eigener Abschnitt hintereinander. Je Sonderart eine kleine Funktion in einer Tabelle löst das auf. Jede neue Sonderart macht die Funktion heute länger. Aufwand mittel, Tests vorhanden.
- **Anmeldung:** 945 Zeilen mit drei Aufgaben: Anmelden und Sitzungen, Zwei-Faktor-Codes, Zugangsschlüssel für Programme. Trennen in drei Dateien ist reines Verschieben. Aufwand klein.
- **Programmstart:** 167 Zeilen. Der Kommentar verspricht, dass Datenbank und Sperre beim Ende sauber geschlossen werden; die meisten Fehlerwege beenden das Programm aber sofort und überspringen das. Trennen in „vorbereiten“ und „bedienen“, Fehler nur noch zurückgeben. Aufwand klein, Risiko mittel, für den Start selbst gibt es kaum Tests.

Bleiben kann die Liste der Hintergrundaufgaben (`cmd/andon/jobs.go`).

Beleg: `internal/services/widgetlib/display.go:250`, `internal/services/auth/auth.go:526`, `internal/services/auth/auth.go:797`, `cmd/andon/main.go:51`.

**10b Datenbankschicht.** Die Datenbankschicht soll nach Themen geteilt sein. Das Paket `misc` („Verschiedenes“) enthält aber Freigaben, Designs, Instanzeinstellungen, das Protokoll und gelernte Modelle. Das Paket `data` („Daten“) enthält Zwischenspeicher, Messwerte, Hinweise, Benachrichtigungen, Linkstatus und Mails, zusammen 18 Tabellen. Am Namen erkennt niemand, wo etwas steht. Drei Hilfsfunktionen („leerer Text wird zu nichts“ und zwei ähnliche) stehen je in vier Paketen wortgleich.

Vorschlag: zuerst die Hilfen einmal nach `db` legen. Danach die Themen herauslösen, beginnend mit den Hinweisen und den Einstellungen; beim zweiten lässt sich Fund 2 gleich mit erledigen.

Aufwand: Hilfen klein, Aufteilung mittel (21 und 23 Dateien binden die Pakete ein). Risiko gering, es wird nur verschoben, der Übersetzer prüft mit.

Beleg: `internal/repos/misc/misc.go:1`, `internal/repos/data/data.go:1`; Hilfen `internal/repos/misc/misc.go:420`–`434`, `internal/repos/data/data.go:535`–`549`, `internal/repos/users/users.go:341`–`355`, `internal/repos/auth/auth.go:390`, `:408`, `internal/repos/content/boards.go:513`.

**10c Oberfläche, Quellen.** Die genannten Nähte bestehen weiter: Das Hauptskript enthält die Wandanzeige und die Mehrwertsteuer-Werkbank, obwohl nur einzelne Seiten sie brauchen, und die Detail-Fenster des Heimlabors stehen zu fünfzehnt in einer Datei. Dazu kommen Dateien, deren Name nicht sagt, was darin ist. GitHub, Strompreise, Wetterwarnungen und der Passwort-Tresor liegen zusammen in `household.go`. `homelabx.go` enthält Speicherprognose, Anmeldungen, Internettempo und Wetterwarnungen. `more.go`, `extra.go` und `integrations.go` sind Restesammlungen. Wer einen Dienst ändert, findet ihn nur über die Suche; die Dateien wachsen, bis die Strukturprüfung bremst, wie bei PR #274.

Vorschlag: Je Dienst oder Thema eine Datei, jeweils dann, wenn ohnehin daran gearbeitet wird. Werkbank und Wandanzeige in eigene Skripte.

Aufwand: je Go-Datei klein (nur Verschieben), Hauptskript mittel. Risiko gering bei Go; beim Skript mittel, weil es nur Browser-Prüfungen von Hand gibt.

Bleiben können: die Liste der Aufzeichner in `history.go`, die Tabelle der Vorlagenhilfen und die langen Ablauftests.

Beleg: `internal/web/static/andon.js:2`, `:1285`, `:2580`, `internal/widgets/detail_homelab.go:36`, `internal/sources/household.go:1`, `internal/metrics/homelabx.go:1`, `internal/widgets/more.go:1`, `internal/widgets/extra.go:1`, `internal/widgets/integrations.go:309`, `internal/web/routes_more.go:25`, `internal/sources/ninja.go:213`, `internal/widgets/start.go:206`.

## Seit dem letzten Audit
Behoben ist keiner der zehn Funde vom 14.11.2026, abgelehnt auch keiner.

- **1 Namen der Instanzeinstellungen:** offen, jetzt Fund 2.
- **2 Regeln lesen die Systemuhr:** offen. Der Analyselauf gibt jeder Regel seinen Zeitpunkt mit, 14 Aufrufe fragen trotzdem die Uhr des Rechners. Dasselbe tun vier Stellen in den Kennzahlen, die laut `ARCHITECTURE.md` nur rechnen sollen. Für diese Stellen kann ein Test die Zeit nicht festlegen; Fehler an Tages- und Monatsgrenzen fallen so nicht auf. Beleg: `internal/rules/devops.go:235`, `internal/rules/pgbackweb.go:37`, `:57`, `internal/rules/hass.go:80`, `internal/rules/ci.go:47`, `:134`, `:149`, `internal/rules/kimai.go:51`, `internal/rules/heartbeats.go:65`, `internal/rules/travel.go:42`, `internal/rules/cross.go:150`, `internal/rules/fediverse.go:58`, `internal/rules/updates.go:69`, `:103`; Kennzahlen `internal/metrics/info.go:31`, `:91`, `internal/metrics/kimai.go:231`, `internal/metrics/integrations.go:90`. Vorschlag: den Zeitpunkt des Laufs überall durchreichen. Aufwand klein bis mittel, Risiko gering.
- **3 Zahl aus einer Einstellung:** offen, jetzt Fund 9.
- **4 SQL in zwei Diensten:** offen, jetzt Fund 8.
- **5 Schichtprüfung nur oben:** offen, jetzt Fund 8.
- **6 Namen der Messreihen:** offen. Wer einen Namen nur beim Schreiben ändert, bekommt still eine leere Kurve. Vorschlag: jeden Namen einmal festlegen. Aufwand klein, Risiko gering. Beleg: `internal/metrics/history.go:162`, `:215`, `:255`; gelesen in `internal/widgets/detail_homelab.go:495`, `:931`, `internal/widgets/detail_money.go:48`, `:472`, `internal/widgets/detail_net.go:188`, `:231`, `internal/widgets/catalog_net.go:269`, `internal/metrics/homelabx.go:189`.
- **7 Form der Werte in Hinweisen:** offen, jetzt Fund 9.
- **8 „Zertifikat prüfen“ in vier Formen:** offen. Neu gesehen: Adresse, Zugang und Zertifikatsangabe werden in den Diensten an 25 Stellen einzeln zusammengesetzt. Vorschlag: eine Funktion, die aus der Verbindung alle drei Angaben liefert. Aufwand mittel, Risiko mittel, weil jeder Dienst darüber läuft. Beleg: der vollständige Weg `internal/services/svcdata/svcdata.go:551`; der andere in `internal/services/vendors/vendors.go:189`, `internal/services/verbund/customers.go:567`, `internal/services/sites/write.go:31`, `internal/services/receipts/receipts.go:302`; Zertifikat `internal/drivers/services/services.go:91`, `:107`, `internal/drivers/services/keyed.go:83`, `internal/drivers/services/backups.go:63`, `internal/outbound/target.go:7`.
- **9 Ladeablauf der Werkbänke:** offen, jetzt Fund 7.
- **10 Bestandsliste:** offen, jetzt Fund 10.

Daneben gesehen, nach Nutzen hinter den zehn Funden: Das Grundgerüst der Seite steht 79-mal in den Vorlagen (`internal/web/templates/feeds.html:3`, `internal/web/templates/base.html:6`).
