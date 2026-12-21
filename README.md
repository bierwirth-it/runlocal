# RunLocal

Handler für `runlocal:`-Links unter Windows. Ein Klick auf einen Link wie

```
runlocal:kunde-zeigen?nummer=70001
```

startet ein lokal installiertes Programm mit fest vorgegebenen Argumenten. Typischer Einsatz: Ein KI-Assistent, ein Intranet oder ein Ticketsystem erzeugt Links, die einen Datensatz direkt im ERP-Client oder in einer anderen Desktop-Anwendung öffnen. Das Programm läuft dabei mit den Rechten des angemeldeten Benutzers.

RunLocal startet nur, was in der Konfiguration freigegeben ist. Der Link wählt eine Funktion und liefert Werte für deren Parameter. Programm, feste Argumente und erlaubte Werte legt allein die Konfiguration fest.

## Sicherheitsmodell

- **Allowlist:** Nur Funktionen aus der Konfiguration sind aufrufbar. Unbekannte Funktionen, deaktivierte Funktionen und unbekannte Parameter werden abgelehnt.
- **Feste Anteile:** Programmpfad und Argumente stehen in der Konfiguration. Der Link kann nur Platzhalter füllen, nie einen Befehl wie „löschen“ statt „zeigen“ einsetzen, sofern die Funktion das nicht ausdrücklich als Parameter vorsieht.
- **Wertprüfung:** Jeder Parameter hat ein Muster (regulärer Ausdruck), das den gesamten Wert abdecken muss, und eine Maximallänge (Standard 256). Steuerzeichen und doppelte Anführungszeichen sind unabhängig vom Muster verboten.
- **Keine Shell:** Das Programm wird direkt gestartet, nicht über `cmd.exe`. Umleitungen, `&`, `|` und Ähnliches haben keine Wirkung.
- **Rückfrage:** Funktionen mit `"confirm": true` zeigen vor dem Start an, was ausgeführt wird, und warten auf „Ja“.
- **Geschützte Konfiguration:** Das MSI legt `%ProgramData%\RunLocal` mit eigener Berechtigung an: SYSTEM und Administratoren Vollzugriff, Benutzer nur Lesen. Eine Benutzersitzung (und damit auch ein Programm, das als Benutzer läuft) kann die Funktionsliste nicht ändern. Der Handler liest die Konfiguration nur von diesem Pfad.
- **Protokoll:** Jeder Aufruf wird mit Ergebnis protokolliert, siehe [Protokoll](#protokoll).

Schreibende Funktionen (z. B. „Datensatz neu, vorbelegt“) sollten das Zielprogramm nur öffnen und das Speichern dem Benutzer überlassen. Ob das möglich ist, hängt vom Zielprogramm ab.

## Installation

Das MSI aus den [Releases](https://github.com/bierwirth-it/runlocal/releases) installiert pro Rechner:

| Pfad | Inhalt |
|---|---|
| `%ProgramFiles%\RunLocal\runlocal.exe` | Handler (ohne Konsolenfenster) |
| `%ProgramFiles%\RunLocal\runlocal-cli.exe` | Dasselbe Programm als Konsolenvariante für `check` und `test` |
| `%ProgramData%\RunLocal\runlocal.json` | Konfiguration (Standard: nur Funktion `selbsttest`) |
| `HKLM\SOFTWARE\Classes\runlocal` | Registrierung des URL-Protokolls |

Manuell: `msiexec /i RunLocal-<version>.msi /qn`. Verteilung und zentrale Konfiguration per Gruppenrichtlinie: siehe [docs/gruppenrichtlinien.md](docs/gruppenrichtlinien.md).

Nach der Installation testen: `Win+R` → `runlocal:selbsttest` öffnet den Editor.

Eine bei Updates bereits vorhandene `runlocal.json` überschreibt das MSI nicht.

## Konfiguration

```json
{
  "version": 1,
  "functions": {
    "kunde-zeigen": {
      "description": "Kundenstamm im ERP-Client anzeigen",
      "executable": "\\\\erp-server\\erp\\bin\\launcher.exe",
      "commandLine": "[Kunde] {nummer} zeigen",
      "params": {
        "nummer": { "pattern": "[0-9]{1,10}", "required": true }
      }
    }
  }
}
```

Vollständiges Beispiel: [examples/erp-client.json](examples/erp-client.json).

### Funktion

| Feld | Pflicht | Bedeutung |
|---|---|---|
| `description` | nein | Text für Rückfrage, Fehlermeldung und `check` |
| `executable` | ja | Absoluter Pfad (`C:\...` oder `\\server\...`) |
| `args` | nein | Liste der Argumente. Jedes wird einzeln korrekt gequotet. Ein Argument, das einen leeren optionalen Parameter enthält, entfällt ganz. |
| `commandLine` | nein | Alternative zu `args`: die Argumentzeile wird unverändert übergeben. Für Programme mit eigener Syntax. Werte mit Leerzeichen hier selbst in `"…"` setzen. |
| `workingDir` | nein | Arbeitsverzeichnis, Standard: Ordner des Programms |
| `confirm` | nein | `true` = Rückfrage vor dem Start |
| `enabled` | nein | `false` = Funktion gesperrt |
| `params` | nein | Erlaubte Parameter, siehe unten |

Funktionsnamen: Kleinbuchstaben, Ziffern, `-` und `_`, höchstens 64 Zeichen.

### Parameter

| Feld | Bedeutung |
|---|---|
| `pattern` | Pflicht. Regulärer Ausdruck (Go-RE2-Syntax), der den ganzen Wert abdecken muss. `^`/`$` sind nicht nötig. |
| `required` | Parameter muss im Link stehen |
| `default` | Wert, wenn der Parameter fehlt (muss zum Muster passen) |
| `maxLength` | Maximale Länge, Standard 256 |
| `description` | Erläuterung |

Platzhalter in `args`, `commandLine` und `workingDir`: `{name}`. Eine wörtliche geschweifte Klammer schreibt man `{{` bzw. `}}`.

Muster eng fassen: Nummern als `[0-9]{1,10}`, feste Auswahl als `Verkauf|Einkauf`. Ein Muster wie `.*` hebt den Schutz auf. Werte, die mit `-` oder `/` beginnen können, werden vom Zielprogramm unter Umständen als Option gelesen.

### Protokoll (optional)

```json
"log": { "retentionDays": 7, "maxFileSizeKB": 1024 }
```

| Feld | Standard | Bereich |
|---|---|---|
| `retentionDays` | 7 | 1–365 Tage, heute mitgezählt |
| `maxFileSizeKB` | 1024 | 16–102400 KB je Tagesdatei |

### Linkformat

```
runlocal:<funktion>?<param>=<wert>&<param>=<wert>
runlocal://<funktion>/?<param>=<wert>
```

Werte sind URL-kodiert (`%20` für Leerzeichen). Jeder Parameter darf nur einmal vorkommen.

## Links aus Chat-Oberflächen (https-Weiterleitung)

Oberflächen wie Open WebUI machen nur `http:`- und `https:`-Links klickbar. Für sie gibt es im Ordner `web/` eine kleine Weiterleitungsseite: `https://<host>/kunde-zeigen?nummer=70001` leitet auf `runlocal:kunde-zeigen?nummer=70001` weiter. Das Image `ghcr.io/bierwirth-it/runlocal-web` ist öffentlich, die passende [`docker-compose.yml`](docker-compose.yml) nutzt Coolify-Magic-Variables. Einrichtung Schritt für Schritt in Coolify: [docs/coolify-weiterleitung.md](docs/coolify-weiterleitung.md).

## Prüfen und Testen

```
runlocal-cli.exe check                         prüft %ProgramData%\RunLocal\runlocal.json
runlocal-cli.exe check \\server\share\runlocal.json
runlocal-cli.exe test "runlocal:kunde-zeigen?nummer=70001"
runlocal-cli.exe test "runlocal:kunde-zeigen?nummer=70001" C:\temp\entwurf.json
runlocal-cli.exe log                       letzte 20 Protokolleinträge des angemeldeten Benutzers
```

`test` zeigt den fertigen Aufruf, ohne etwas zu starten. Vor dem Verteilen einer neuen Konfiguration immer `check` laufen lassen: Eine ungültige Datei sperrt alle Funktionen, bis sie korrigiert ist.

## Protokoll

Jeder Klick auf einen Link wird pro Benutzer protokolliert:

```
%LOCALAPPDATA%\RunLocal\logs\runlocal-2026-12-21.log
```

Eine Zeile je Aufruf, mit Ergebnis, Funktion, Prozess-ID, Fehlergrund, tatsächlich ausgeführtem Aufruf und Link:

```
2026-12-21 13:05:01 | gestartet | Funktion=kunde-zeigen | PID=8812 | Aufruf=\\erp-server\erp\bin\launcher.exe [Kunde] 70001 zeigen | Link=runlocal:kunde-zeigen?nummer=70001
2026-12-21 13:06:12 | abgelehnt | Funktion=kunde-zeigen | Fehler=Parameter "nummer" hat einen unzulässigen Wert | Link=runlocal:kunde-zeigen?nummer=7%20x
2026-12-21 13:07:40 | abgebrochen | Funktion=angebot-neu | Aufruf=... | Link=...
2026-12-21 13:08:02 | fehler | Funktion=kunde-zeigen | Fehler=Programm nicht gefunden: ... | Aufruf=... | Link=...
```

| Status | Bedeutung |
|---|---|
| `gestartet` | Programm wurde gestartet (PID). Ob das Zielprogramm den Datensatz danach öffnet, sieht RunLocal nicht. |
| `abgelehnt` | Link verstößt gegen die Konfiguration: unbekannte oder gesperrte Funktion, unbekannter Parameter, Wert passt nicht zum Muster |
| `abgebrochen` | Benutzer hat die Rückfrage mit „Nein“ beantwortet |
| `fehler` | Konfiguration nicht lesbar, Programm nicht gefunden oder Start fehlgeschlagen |

Verwaltung:

- **Pro Tag eine Datei.** Dateien älter als `retentionDays` (Standard 7 Tage) löscht RunLocal bei jedem Aufruf selbst.
- **Größenbegrenzung:** Erreicht die Tagesdatei `maxFileSizeKB` (Standard 1 MB), wird sie in `runlocal-<datum>.1.log` umbenannt und neu begonnen. Eine ältere `.1`-Datei desselben Tages wird dabei ersetzt. Platzbedarf höchstens Tage × 2 × Maximalgröße, mit Standardwerten 14 MB je Benutzer. Eine Zeile hat etwa 200–400 Byte, 1 MB reicht für mehrere tausend Aufrufe am Tag.
- Fehlermeldungen an den Benutzer nennen den Protokollordner.

Anzeigen: `runlocal-cli.exe log` (letzte 20 Einträge) oder `runlocal-cli.exe log 100`. Auf Terminalservern liegt das Protokoll im Profil des jeweiligen Benutzers.

## Browser-Rückfrage

Chrome und Edge fragen vor dem Öffnen externer Protokolle nach („runlocal.exe öffnen?“). Für die Adresse der Weiterleitung lässt sich das per Richtlinie `AutoLaunchProtocolsFromOrigins` abschalten:

- **Per GPO:** Registrierungselement oder ADMX-Vorlage, siehe [docs/gruppenrichtlinien.md](docs/gruppenrichtlinien.md#4-browser-rückfrage-bei-externen-protokollen).
- **Ohne GPO:** `tools\Set-RunLocalBrowserPolicy.ps1 -Origin https://runlocal.intern.example` (als Administrator) oder bei der Installation `msiexec /i RunLocal-<version>.msi ALLOWEDORIGIN=https://runlocal.intern.example`.

Das öffentliche MSI setzt ohne `ALLOWEDORIGIN` keine Browser-Richtlinien.

## Bauen

Voraussetzung: Go 1.24 oder neuer.

```
go test ./...
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H windowsgui" -o dist/runlocal.exe ./cmd/runlocal
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o dist/runlocal-cli.exe ./cmd/runlocal
```

Das MSI entsteht mit [WiX Toolset v5](https://wixtoolset.org/) unter Windows:

```
dotnet tool install --global wix --version 5.0.2
wix build installer/runlocal.wxs -arch x64 -d Version=1.0.0 -d BinDir=dist -o dist/RunLocal-1.0.0.msi
```

GitHub Actions baut bei jedem Tag `v*.*.*` Exe und MSI, installiert das Paket testweise, prüft Registrierung und Konfiguration und hängt beides an das Release. Das Image der Weiterleitung entsteht bei jedem Push auf `main` (`latest`) und bei jedem Tag (Versionsnummer).

## Lizenz

MIT, siehe [LICENSE](LICENSE).
