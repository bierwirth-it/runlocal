# Weiterleitung in Coolify einrichten

Manche Oberflächen machen nur `http:`- und `https:`-Links klickbar. Ein Beispiel ist Open WebUI: Ein Markdown-Link auf `runlocal:…` erscheint dort als Text ohne Ziel. Abhilfe schafft eine kleine Weiterleitungsseite:

```
https://runlocal.intern.example/kunde-zeigen?nummer=70001
   → Seite leitet weiter auf  runlocal:kunde-zeigen?nummer=70001
   → Browser fragt „RunLocal öffnen?“ → runlocal.exe startet die Funktion
```

Die Seite setzt nur `runlocal:` vor Pfad und Parameter und prüft die Form des Funktionsnamens. Was erlaubt ist, entscheidet weiterhin der Handler auf dem Rechner anhand seiner Konfiguration. Auf fremde Adressen leitet die Seite nicht weiter.

Der Code liegt im Ordner `web/` dieses Repos: statische Seite, nginx-Konfiguration, Dockerfile. Coolify baut das Image direkt aus dem öffentlichen Repo, eine eigene Registry ist nicht nötig.

## Voraussetzungen

- Coolify v4 mit einem Server, der GitHub und Docker Hub erreicht (für das Basis-Image `nginxinc/nginx-unprivileged`).
- Ein interner DNS-Name, der auf den Coolify-Server zeigt, z. B. `runlocal.intern.example`. Alternativ eine Wildcard-Domain, die Coolify bereits verwendet.

## Schritt 1: Projekt anlegen

1. In Coolify links **Projects** öffnen.
2. **+ Add** klicken, Name `RunLocal`, optional eine Beschreibung, **Continue**.
3. Das Projekt öffnet sich mit der Umgebung **production**. Diese anklicken.

Ein vorhandenes Projekt geht genauso, dann dort in die gewünschte Umgebung wechseln.

## Schritt 2: Ressource aus dem öffentlichen Repo anlegen

1. **+ New** (bzw. **+ Add New Resource**) klicken.
2. Unter *Git Based* **Public Repository** wählen.
3. Server auswählen (bei nur einem Server entfällt der Schritt) und ggf. die Destination (Standard-Docker-Netz).
4. Repository-URL eintragen:
   ```
   https://github.com/bierwirth-it/runlocal
   ```
   **Check repository** klicken.
5. Felder ausfüllen:

   | Feld | Wert |
   |---|---|
   | Branch | `main` |
   | Build Pack | **Dockerfile** |
   | Base Directory | `/web` |
   | Dockerfile Location | `/Dockerfile` |
   | Ports Exposes | `8080` |

   Wichtig ist **Base Directory `/web`**: Dort liegen Dockerfile und Seite. Mit `/` findet Coolify kein Dockerfile.
6. **Continue**. Coolify legt die Anwendung an und öffnet die Konfiguration.

## Schritt 3: Name und Domain

Reiter **General**:

1. **Name**: z. B. `runlocal-weiterleitung`.
2. **Domains**: die interne Adresse mit Schema, z. B.
   ```
   https://runlocal.intern.example
   ```
   - Mit `https://` holt Coolify ein Let's-Encrypt-Zertifikat. Das klappt nur, wenn der Name öffentlich auflösbar ist oder eine Wildcard-Zertifikatskonfiguration existiert.
   - Für rein interne Namen ohne gültiges Zertifikat `http://runlocal.intern.example` eintragen. Open WebUI akzeptiert auch `http:`-Links. Mit einem selbst signierten Zertifikat zeigt der Browser dagegen eine Warnung, bevor weitergeleitet wird.
3. **Save** klicken.

Eine Port-Angabe in der Domain ist nicht nötig. Coolify leitet auf den Port aus *Ports Exposes* (8080).

## Schritt 4: Health Check

Reiter **Healthcheck**:

| Feld | Wert |
|---|---|
| Enabled | an |
| Path | `/healthz` |
| Port | `8080` |
| Scheme | `http` |
| Return Code | `200` |

**Save**. Das Image bringt zusätzlich einen eigenen Docker-Healthcheck mit, beides prüft denselben Endpunkt.

Umgebungsvariablen, Volumes oder Secrets braucht die Seite nicht.

## Schritt 5: Deploy

1. Oben rechts **Deploy** klicken.
2. Im Reiter **Deployments** bzw. in der Log-Ansicht durchläuft der Build: Repo klonen, `docker build` in `/web`, Container starten.
3. Nach ca. einer Minute zeigt die Anwendung den Status **Running (healthy)**.

## Schritt 6: Prüfen

Im Browser auf einem Rechner aus dem internen Netz:

| Aufruf | Erwartung |
|---|---|
| `https://runlocal.intern.example/healthz` | Text `ok` |
| `https://runlocal.intern.example/` | „RunLocal-Weiterleitung ist bereit.“ |
| `https://runlocal.intern.example/a%20b` | „Ungültiger Link.“ |
| `https://runlocal.intern.example/selbsttest` | Browser fragt, ob RunLocal geöffnet werden soll. Nach „Öffnen“ startet der Editor (Standardfunktion aus dem MSI). |

Der letzte Test setzt voraus, dass RunLocal auf dem Rechner installiert ist. Ohne Installation passiert beim Klick nichts, und die Seite zeigt nur „Die Anwendung wird geöffnet …“.

Per Kommandozeile:

```
curl -s https://runlocal.intern.example/healthz
```

## Schritt 7: Links erzeugen

Aus `runlocal:<funktion>?<parameter>` wird `https://runlocal.intern.example/<funktion>?<parameter>`:

| Handler-Link | Link für den Chat |
|---|---|
| `runlocal:kunde-zeigen?nummer=70001` | `https://runlocal.intern.example/kunde-zeigen?nummer=70001` |
| `runlocal:angebot-neu?kunde=5&betreff=Anfrage%2012` | `https://runlocal.intern.example/angebot-neu?kunde=5&betreff=Anfrage%2012` |

Im Chat als Markdown-Link ausgeben lassen, z. B. im Systemprompt oder in der Beschreibung eines Werkzeugs:

```
Wenn du einen Kunden nennst, gib einen Link zum Öffnen aus:
[Kunde <nummer> öffnen](https://runlocal.intern.example/kunde-zeigen?nummer=<nummer>)
```

Open WebUI öffnet Links in einem neuen Tab. Nach der Bestätigung im Browser kann der Tab geschlossen werden. Die Seite zeigt dafür einen Hinweis und einen Knopf **Erneut öffnen**.

## Schritt 8: Browser-Rückfrage für diese Adresse abschalten (optional)

Ohne Richtlinie fragt der Browser bei jedem Link nach. In der Gruppenrichtlinie `AutoLaunchProtocolsFromOrigins` (Edge und Chrome) als Herkunft die **Adresse der Weiterleitung** eintragen, nicht die von Open WebUI. Die Weiterleitungsseite ist es, die `runlocal:` öffnet:

```json
[{"protocol": "runlocal", "allowed_origins": ["https://runlocal.intern.example"]}]
```

Details: [gruppenrichtlinien.md](gruppenrichtlinien.md#4-browser-rückfrage-bei-externen-protokollen).

## Aktualisieren

Coolify zieht Änderungen aus dem öffentlichen Repo nicht automatisch. Nach einem neuen Stand im Repo die Anwendung öffnen und **Redeploy** klicken.

Wer einen festen Stand will, statt immer `main` zu verwenden, trägt unter **General → Git Source** einen Tag oder Commit (z. B. `v0.2.0`) ein.

## Fehlersuche

| Symptom | Ursache und Abhilfe |
|---|---|
| Build bricht ab, Dockerfile nicht gefunden | Base Directory steht nicht auf `/web`. |
| Status bleibt *starting* oder *unhealthy* | Health Check auf Port `8080` und Pfad `/healthz` prüfen. |
| Domain liefert 404 oder 503 | Container noch nicht *healthy*, oder DNS-Name zeigt nicht auf den Coolify-Server. |
| Seite lädt, aber nichts öffnet sich | RunLocal auf dem Rechner nicht installiert, oder die Browser-Rückfrage wurde weggeklickt. Test: `Win+R` → `runlocal:selbsttest`. |
| Handler meldet „Funktion … ist nicht freigegeben“ | Funktion fehlt in `%ProgramData%\RunLocal\runlocal.json` oder ist deaktiviert. |
