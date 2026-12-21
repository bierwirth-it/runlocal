# Weiterleitung in Coolify einrichten

Manche Oberflächen machen nur `http:`- und `https:`-Links klickbar. Ein Beispiel ist Open WebUI: Ein Markdown-Link auf `runlocal:…` erscheint dort als Text ohne Ziel. Abhilfe schafft eine kleine Weiterleitungsseite:

```
https://runlocal.intern.example/kunde-zeigen?nummer=70001
   → Seite leitet weiter auf  runlocal:kunde-zeigen?nummer=70001
   → Browser fragt „RunLocal öffnen?“ → runlocal.exe startet die Funktion
```

Die Seite setzt nur `runlocal:` vor Pfad und Parameter und prüft die Form des Funktionsnamens. Was erlaubt ist, entscheidet weiterhin der Handler auf dem Rechner anhand seiner Konfiguration. Auf fremde Adressen leitet die Seite nicht weiter.

GitHub Actions baut das Image bei jeder Änderung und legt es öffentlich in der GitHub Container Registry ab:

```
ghcr.io/bierwirth-it/runlocal-web:latest     aktueller Stand von main
ghcr.io/bierwirth-it/runlocal-web:0.2.0      fester Stand eines Release
```

Coolify baut nichts selbst, es lädt nur das fertige Image. Ein Registry-Zugang ist nicht nötig.

## Voraussetzungen

- Coolify v4 (getestet mit 4.7) mit einem Server, der `ghcr.io` erreicht.
- Ein interner DNS-Name, der auf den Coolify-Server zeigt, z. B. `runlocal.intern.example`. Alternativ eine Wildcard-Domain, die Coolify bereits verwendet.

## Die Compose-Datei

Die Datei liegt im Repo als [`docker-compose.yml`](../docker-compose.yml):

```yaml
services:
  runlocalweb:
    image: ghcr.io/bierwirth-it/runlocal-web:${RUNLOCAL_WEB_VERSION:-latest}
    restart: unless-stopped
    environment:
      - SERVICE_URL_RUNLOCALWEB_8080
      - RUNLOCAL_WEB_VERSION=${RUNLOCAL_WEB_VERSION:-latest}
    expose:
      - "8080"
    read_only: true
    tmpfs:
      - /tmp
    cap_drop:
      - ALL
    security_opt:
      - no-new-privileges:true
    healthcheck:
      test: ["CMD", "wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8080/healthz"]
      interval: 30s
      timeout: 3s
      retries: 3
      start_period: 5s
```

| Eintrag | Wirkung in Coolify |
|---|---|
| `SERVICE_URL_RUNLOCALWEB_8080` | Coolify-Magic-Variable. Ordnet dem Dienst `runlocalweb` eine Domain zu und leitet Anfragen auf den Container-Port `8080`. Bei einer Wildcard-Domain auf dem Server erzeugt Coolify die Adresse selbst, sonst trägt man sie unter *Domains* ein. Coolify legt dazu `SERVICE_URL_RUNLOCALWEB` und `SERVICE_FQDN_RUNLOCALWEB` an. |
| `RUNLOCAL_WEB_VERSION` | Erscheint unter *Environment Variables* mit dem Wert `latest`. Für einen festen Stand z. B. `0.2.0` eintragen und neu deployen. |
| `healthcheck` | Coolify und der Proxy leiten erst weiter, wenn der Container *healthy* ist. Der Reiter *Healthcheck* von Coolify wird bei Compose nicht verwendet. |
| `read_only`, `tmpfs`, `cap_drop`, `no-new-privileges` | Härtung: Dateisystem nur lesbar (bis auf `/tmp`), keine Zusatzrechte. Der Container läuft ohnehin nicht als root. |

Secrets, Volumes oder weitere Variablen braucht die Seite nicht.

## Schritt 1: Projekt anlegen

1. In Coolify links **Projects** öffnen.
2. **+ Add** klicken, Name `RunLocal`, **Continue**.
3. Die Umgebung **production** anklicken.

Ein vorhandenes Projekt geht genauso, dann dort in die gewünschte Umgebung wechseln.

## Schritt 2: Ressource anlegen

Es gibt zwei gleichwertige Wege. **Weg A** ist empfohlen, weil Coolify die Compose-Datei dann aus dem Repo liest und Änderungen daran beim nächsten Deploy übernimmt.

### Weg A: Compose aus dem Repo (empfohlen)

1. **+ New** klicken.
2. Unter *Git Based* **Public Repository** wählen.
3. Server und ggf. Destination auswählen (bei nur einem Server entfällt der Schritt).
4. Repository-URL eintragen und **Check repository** klicken:
   ```
   https://github.com/bierwirth-it/runlocal
   ```
5. Felder ausfüllen:

   | Feld | Wert |
   |---|---|
   | Branch | `main` |
   | Build Pack | **Docker Compose** |
   | Base Directory | `/` |
   | Docker Compose Location | `/docker-compose.yml` |

6. **Continue**. Coolify lädt die Compose-Datei und zeigt den Dienst `runlocalweb`.

### Weg B: Compose einfügen

Für Coolify-Server ohne Zugriff auf GitHub-Repos:

1. **+ New** → **Docker Compose Empty**.
2. Den Inhalt aus [Die Compose-Datei](#die-compose-datei) einfügen.
3. **Save**.

Änderungen an der Compose-Datei muss man hier selbst nachtragen (*Edit Compose File*).

## Schritt 3: Domain eintragen

Reiter **General**, Abschnitt **Domains**:

1. Beim Dienst **runlocalweb** die Adresse mit Schema **und Container-Port** eintragen:
   ```
   https://runlocal.intern.example:8080
   ```
   Die Endung `:8080` ist nur die Angabe für den Proxy, welcher Container-Port die Anfragen bekommt. Aufgerufen wird die Seite weiter ohne Port, also `https://runlocal.intern.example/…`.
2. Zum Schema:
   - Mit `https://` holt Coolify ein Let's-Encrypt-Zertifikat. Das klappt nur, wenn der Name öffentlich auflösbar ist oder eine Wildcard-Zertifikatskonfiguration existiert.
   - Für rein interne Namen ohne gültiges Zertifikat `http://…:8080` eintragen. Open WebUI akzeptiert auch `http:`-Links. Mit einem selbst signierten Zertifikat zeigt der Browser dagegen eine Warnung, bevor weitergeleitet wird.
3. **Save** klicken.

Hat der Server eine Wildcard-Domain, steht dort bereits eine erzeugte Adresse. Diese kann man übernehmen oder ersetzen.

## Schritt 4: Version festlegen (optional)

Reiter **Environment Variables**:

| Variable | Wert |
|---|---|
| `RUNLOCAL_WEB_VERSION` | `latest` (Standard) oder ein Release, z. B. `0.2.0` |

Die Variablen `SERVICE_URL_RUNLOCALWEB…` und `SERVICE_FQDN_RUNLOCALWEB` verwaltet Coolify aus der Domain-Einstellung. Sie werden nicht von Hand geändert.

## Schritt 5: Deploy

1. Oben rechts **Deploy** klicken.
2. Im Deployment-Log: Image laden, Container starten. Das dauert nur wenige Sekunden, weil nichts gebaut wird.
3. Die Anwendung zeigt danach den Status **Running (healthy)**.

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

- Bei `RUNLOCAL_WEB_VERSION=latest`: In Coolify **Redeploy** klicken. Coolify lädt das aktuelle Image.
- Bei fester Version: Wert auf das neue Release setzen (Liste unter [Releases](https://github.com/bierwirth-it/runlocal/releases)), dann **Redeploy**.

Coolify prüft nicht selbst auf neue Images.

## Alternative ohne Compose: Ressource „Docker Image“

Wer keine Compose-Datei will:

1. **+ New** → **Docker Image**.
2. Image: `ghcr.io/bierwirth-it/runlocal-web:latest` (oder `:0.2.0`).
3. **Ports Exposes**: `8080`.
4. **Domains**: `https://runlocal.intern.example` (hier ohne Port).
5. Reiter **Healthcheck**: aktivieren, Path `/healthz`, Port `8080`.
6. **Deploy**.

Die Härtung aus der Compose-Datei (nur lesbares Dateisystem usw.) entfällt dabei, sofern man sie nicht unter *Advanced* bzw. *Custom Docker Options* nachträgt (`--read-only --tmpfs /tmp --cap-drop=ALL --security-opt no-new-privileges`).

## Lokal ohne Coolify

```
docker compose -f docker-compose.yml -f docker-compose.local.yml up -d
curl http://localhost:8088/healthz
```

## Fehlersuche

| Symptom | Ursache und Abhilfe |
|---|---|
| Deploy scheitert beim Image-Pull | Server erreicht `ghcr.io` nicht, oder bei `RUNLOCAL_WEB_VERSION` steht eine Version, die es nicht gibt. |
| Domain liefert 503 oder 404 | Container noch nicht *healthy*, Port `:8080` fehlt in der Domain (Compose), oder der DNS-Name zeigt nicht auf den Coolify-Server. |
| Seite lädt, aber nichts öffnet sich | RunLocal auf dem Rechner nicht installiert, oder die Browser-Rückfrage wurde weggeklickt. Test: `Win+R` → `runlocal:selbsttest`. |
| Handler meldet „Funktion … ist nicht freigegeben“ | Funktion fehlt in `%ProgramData%\RunLocal\runlocal.json` oder ist deaktiviert. |
