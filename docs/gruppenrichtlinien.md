# Verteilung per Gruppenrichtlinie

Zwei Gruppenrichtlinienobjekte (oder eines mit beiden Teilen), beide unter **Computerkonfiguration**:

1. **Softwareinstallation:** verteilt das MSI.
2. **Einstellungen → Dateien:** kopiert die zentrale `runlocal.json` auf jeden Rechner.

Die Konfiguration wird dadurch zentral gepflegt: Eine geänderte Datei auf der Freigabe kommt beim nächsten Richtlinien-Refresh auf den Rechnern an (Standard alle 90 Minuten, sofort mit `gpupdate /force`). Das MSI muss für neue Funktionen nicht neu verteilt werden.

## 1. Freigabe vorbereiten

Beispiel: `\\fileserver\Software$\RunLocal\`

```
\\fileserver\Software$\RunLocal\
    RunLocal-1.0.0.msi
    runlocal.json
```

Berechtigungen (Freigabe und NTFS):

| Wer | Recht |
|---|---|
| `Domänencomputer` | Lesen |
| `Authentifizierte Benutzer` | Lesen |
| Administratoren / Pflegende | Ändern |

Wichtig: Normale Benutzer dürfen hier **nicht schreiben**. Wer die `runlocal.json` ändern kann, bestimmt, was auf allen Rechnern per Link gestartet werden darf.

Für die Softwareinstallation den **UNC-Pfad** verwenden, kein Laufwerksbuchstabe: Die Installation läuft beim Start als SYSTEM, bevor Netzlaufwerke verbunden sind.

## 2. MSI verteilen

Gruppenrichtlinienverwaltung (`gpmc.msc`) → GPO erstellen und mit der OU der Rechner (bzw. Terminalserver) verknüpfen → Bearbeiten:

`Computerkonfiguration → Richtlinien → Softwareeinstellungen → Softwareinstallation → Neu → Paket`

- Datei über den UNC-Pfad auswählen: `\\fileserver\Software$\RunLocal\RunLocal-1.0.0.msi`
- Bereitstellungsmethode: **Zugewiesen**
- Transformationen sind nicht nötig.

Die Installation erfolgt beim nächsten Neustart des Rechners.

**Update auf eine neue Version:** neues MSI auf die Freigabe legen, in derselben GPO als neues Paket hinzufügen, Reiter *Aktualisierungen* → altes Paket auswählen → „Paket kann über das vorhandene Paket aktualisiert werden“. Das MSI erkennt Vorgängerversionen ohnehin selbst (gleicher UpgradeCode) und ersetzt sie.

**Terminalserver:** Das Paket ist pro Rechner installiert und gilt für alle Sitzungen. Auf Terminalservern GPO wie oben über die OU der Server zuweisen.

## 3. Konfiguration verteilen

Im selben oder einem eigenen GPO:

`Computerkonfiguration → Einstellungen → Windows-Einstellungen → Dateien → Neu → Datei`

| Feld | Wert |
|---|---|
| Aktion | **Ersetzen** |
| Quelldatei(en) | `\\fileserver\Software$\RunLocal\runlocal.json` |
| Zieldatei | `%ProgramDataDir%\RunLocal\runlocal.json` |

Reiter *Gemeinsam*: „Im Sicherheitskontext des angemeldeten Benutzers ausführen“ **nicht** aktivieren (das Kopieren muss als SYSTEM laufen, Benutzer haben auf den Zielordner nur Leserecht).

Ablauf bei einer Änderung:

1. Entwurf lokal bearbeiten und prüfen:
   `"%ProgramFiles%\RunLocal\runlocal-cli.exe" check C:\temp\runlocal.json`
2. Einzelne Links testen, ohne etwas zu starten:
   `"%ProgramFiles%\RunLocal\runlocal-cli.exe" test "runlocal:kunde-zeigen?nummer=70001" C:\temp\runlocal.json`
3. Datei auf die Freigabe kopieren.
4. Auf einem Rechner `gpupdate /force` und anschließend `runlocal-cli.exe check` ausführen.

Eine ungültige Datei sperrt alle Funktionen, bis sie korrigiert ist. Deshalb Schritt 1 nie auslassen.

### Testen auf einem einzelnen Rechner

Die lokale Datei `%ProgramData%\RunLocal\runlocal.json` können Administratoren direkt bearbeiten (Editor „Als Administrator ausführen“). Änderungen gelten sofort beim nächsten Klick. Beim nächsten Richtlinien-Refresh überschreibt die GPO die Datei wieder mit dem Stand der Freigabe. Für längere Tests den Testrechner per Sicherheitsfilter aus der Dateien-Einstellung herausnehmen.

## 4. Browser: Rückfrage bei externen Protokollen

Edge und Chrome fragen bei jedem `runlocal:`-Link „Soll diese Website RunLocal öffnen?“. Für vertrauenswürdige Seiten (z. B. den internen KI-Assistenten) lässt sich das für diese Herkunft abschalten.

Edge (ADMX-Vorlagen für Microsoft Edge erforderlich):

`Computerkonfiguration → Administrative Vorlagen → Microsoft Edge → „Liste der Protokolle definieren, die ohne Benutzereingabe aus einer Liste von Quellen gestartet werden können“` (`AutoLaunchProtocolsFromOrigins`)

```json
[{"protocol": "runlocal", "allowed_origins": ["https://assistent.intern.example"]}]
```

Chrome: gleichnamige Richtlinie `AutoLaunchProtocolsFromOrigins` in den Chrome-ADMX-Vorlagen.

Ohne diese Richtlinie funktioniert alles ebenfalls, der Benutzer bestätigt dann einmal pro Link (bzw. setzt den Haken „Immer zulassen“).

## Prüfen auf dem Zielrechner

```
reg query HKLM\SOFTWARE\Classes\runlocal\shell\open\command
"%ProgramFiles%\RunLocal\runlocal-cli.exe" version
"%ProgramFiles%\RunLocal\runlocal-cli.exe" check
icacls "%ProgramData%\RunLocal"
```

`icacls` sollte für `VORDEFINIERT\Benutzer` nur `(RX)` zeigen.

Protokoll der Aufrufe je Benutzer: `%LOCALAPPDATA%\RunLocal\logs\runlocal-<datum>.log`, anzeigen mit `runlocal-cli.exe log`. Aufbewahrung und Größe stehen im Abschnitt `log` der zentralen `runlocal.json` und gelten damit für alle Rechner.
