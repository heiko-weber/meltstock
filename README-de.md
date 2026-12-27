# MeltStock

**Projektüberblick, aktuelle Funktionen und Umsetzungsplan (Stand: 18. Dezember 2026)**

[Deutsch](README-de.md) | [English](README-en.md) | [Français](README-fr.md)

## Ziel des Projekts

MeltStock soll die Verwaltung von 3D-Druckmaterialien und den dazugehörigen
physischen Rollen, Flaschen oder anderen Gebinden vereinfachen. Der offizielle
[OpenPrintTag-Standard](https://specs.openprinttag.org/#/) ist die Grundlage für
Material- und Instanzkennungen. MeltStock ergänzt die standardisierten Daten um
Betriebsinformationen wie Lagerort, Alias und Bestandsbewegungen, ohne diese
mit NFC- oder Katalogdaten zu vermischen.

## Was MeltStock heute kann

### Materialkatalog

- Materialien aus einem lokal bereitgestellten OpenPrintTag-Katalog anzeigen.
- Materialien nach Name und Hersteller suchen und nach Klasse, Typ und Tags
  filtern.
- Herstellervorschläge während der Suche anzeigen.
- Materialdetails und offizielle Kennungen aufrufen.
- Material-, Hersteller- und Paket-UUIDs für die Registrierung nachschlagen.
- Katalogdaten bleiben schreibgeschützt; Änderungen am offiziellen Katalog
  werden nicht in MeltStock vorgenommen.

### Inventar und Bestände

- Physische Materialinstanzen mit einer offiziellen `instance_uuid` registrieren.
- Das zugehörige Material auswählen und optional eine `package_uuid` angeben.
  Material- und Paket-UUID werden gegen den aktiven Katalog geprüft.
- Aliase und Lagerorte als lokale Betriebsdaten pflegen.
- Bestände über Bewegungen in Gramm erhöhen oder reduzieren. Jede Bewegung
  benötigt einen Grund und erhält einen Zeitstempel.
- Bewegungsverlauf und Bestand pro Instanz einsehen. Bestände unter null werden
  abgewiesen.
- Inventar nach Suchbegriff und Lagerort filtern, seitenweise anzeigen und den
  gefilterten Bestand als CSV exportieren.
- Bestände nach Material und Lagerort zusammenfassen.

Neue Instanzen beginnen aktuell mit **0 g**. Ein Anfangsbestand wird anschließend
als eigene Bestandsbewegung eingetragen.

### NFC

- OpenPrintTag-NDEF-Daten mit Web NFC auf unterstützten Geräten und Browsern
  auslesen und dekodieren.
- Eine bereits registrierte Instanz anhand ihrer `instance_uuid` im Inventar
  finden und hervorheben.
- Bei einem neuen Tag die ausgelesenen Daten für die Registrierung übernehmen.
- Das Auslesen verändert den Tag nicht. MeltStock schreibt derzeit **nicht** auf
  NFC-Tags.

Eine NFC-UID ist nicht dasselbe wie eine OpenPrintTag-`instance_uuid`. Für Web NFC
ist eine sichere Browserverbindung über HTTPS erforderlich. Auf dem Smartphone
muss außerdem das lokale MeltStock-Zertifikat als vertrauenswürdig installiert
sein.

### Oberfläche und Sprachen

- Ein Dashboard führt zum Materialkatalog und zum Inventar.
- Die Oberfläche bietet eine kompakte Sprachauswahl für Deutsch, Englisch und
  Französisch.
- Die Übersetzung der gesamten Oberfläche ist noch nicht vollständig geprüft;
  einzelne sichtbare Texte können noch fehlen. Materialnamen und Katalogwerte
  bleiben in der Sprache der offiziellen Quelldaten.
- Es gibt bereits responsive Anpassungen. Die Bedienung auf kleinen Displays,
  insbesondere im Inventar mit breiten Tabellen und Formularen, ist aber noch
  nicht ausreichend optimiert.

## Aufbau und Betrieb

MeltStock besteht aus drei Go-Diensten:

| Dienst | Aufgabe |
|---|---|
| `web` | Dashboard, Katalog- und Inventaroberfläche sowie interne API-Weiterleitung |
| `materials` | Schreibgeschützter Katalog, Suche, Detaildaten und UUID-Nachschlagefunktionen |
| `inventory` | Instanzen, lokale Metadaten, Bestände und Bewegungsverlauf in SQLite |

Docker Compose startet die Dienste. Die Weboberfläche ist standardmäßig im
lokalen Netzwerk unter `http://<IP-des-Dockerhosts>:8080/` erreichbar; die
Bind-Adresse und der Port lassen sich über `.env` ändern. Zusätzlich stellt
Caddy HTTPS über eine lokale Zertifizierungsstelle bereit. Die HTTPS-Adresse und
der HTTPS-Port sind ebenfalls konfigurierbar.

Die drei MeltStock-Container werden bei jedem Versions-Tag `v*` nach GitHub
Container Registry (GHCR) veröffentlicht. Für den Betrieb mit den vorgebauten
Images `.env.example` nach `.env` kopieren, `MELTSTOCK_IMAGE_TAG` auf einen
Versions-Tag wie `v0.1.0` setzen und starten:

```sh
docker compose pull
docker compose up -d --no-build
```

`latest` ist der Standard. Zum Bauen aus dem lokalen Checkout stattdessen
`docker compose up -d --build` verwenden. Die Images enthalten nur die
Dienste; der aktive Katalog-Snapshot und seine Indexdateien müssen weiterhin
auf dem Dockerhost vorhanden sein. GitHub legt neu veröffentlichte Container-Pakete zunächst privat an. Für
öffentlichen Abruf müssen die Pakete `meltstock-web`, `meltstock-materials`
und `meltstock-inventory` nach dem ersten Workflow-Lauf
unter **Packages → Package settings → Change visibility → Public** freigegeben
werden. Diese Umstellung auf öffentlich ist bei GitHub nicht rückgängig zu machen.

Falls ältere Images bereits `/data`-Volumes mit Root-Besitz angelegt haben und
die Dienste mit `permission denied` starten, lässt sich der Besitzer des
jeweiligen Volume-Verzeichnisses ohne Löschen der Daten korrigieren:

```sh
docker run --rm --user 0 --volumes-from meltstock-inventory-1 --entrypoint sh ghcr.io/heiko-weber/meltstock-inventory:latest -c 'chown app:app /data'
docker run --rm --user 0 --volumes-from meltstock-materials-1 --entrypoint sh ghcr.io/heiko-weber/meltstock-materials:latest -c 'chown app:app /data'
docker compose up -d
```

Diese Befehle ändern nur das Volume-Wurzelverzeichnis, nicht die Besitzer
vorhandener Dateien.

Das ausgewählte Katalog-Overlay sowie der aktive Katalog-Snapshot samt
erzeugten Indexdateien müssen auf dem Dockerhost vorhanden sein. Das öffentliche
Stammzertifikat kann mit folgendem Befehl exportiert und anschließend auf dem
Smartphone als vertrauenswürdige Zertifizierungsstelle installiert werden:

```sh
docker compose cp https:/data/caddy/pki/authorities/local/root.crt ./meltstock-root-ca.crt
```

### Katalog aktualisieren

Der Katalog wird über ein Wartungswerkzeug auf dem Dockerhost aktualisiert,
nicht über die Weboberfläche. In `config/catalog-sources.json` sind der
offizielle OpenPrintTag-Katalog (`official`) und die korrigierte Fassung
(`rosa3d-corrected`) auswählbar. Standardmäßig ist die korrigierte Fassung
eingestellt. Die Vorschau prüft den vorhandenen lokalen Checkout, ohne ihn
abzurufen oder einen Snapshot anzulegen:

```sh
python3 tools/prepare-catalog-source.py --source official
```

Für ein Update den gewünschten Checkout sauber und per Fast-Forward abrufen und
einen validierten, zunächst inaktiven Snapshot erzeugen:

```sh
python3 tools/prepare-catalog-source.py --source official --fetch --prepare
```

`--source` kann durch `rosa3d-corrected` ersetzt werden. Das Werkzeug lehnt
Schemaänderungen und nicht per Fast-Forward aktualisierbare Checkouts ab. Nach
Prüfung des erzeugten Snapshots den ausgegebenen Namen anstelle von `NAME`
einsetzen:

```sh
python3 tools/catalog-switch.py verify --name NAME
python3 tools/catalog-switch.py activate --name NAME
docker compose up -d --force-recreate materials
```

Für einen Rollback anschließend den Dienst ebenfalls neu erstellen:

```sh
python3 tools/catalog-switch.py rollback
docker compose up -d --force-recreate materials
```

Den privaten Schlüssel der Zertifizierungsstelle (`root.key`) niemals
weitergeben. MeltStock hat derzeit keine Anmeldung und keine Rollenverwaltung.
Der Zugriff muss daher auf ein vertrauenswürdiges Netzwerk beschränkt bleiben;
die Ports dürfen nicht ins öffentliche Internet weitergeleitet werden.

## Was noch gebaut werden soll

### Nächste Ausbauschritte

1. **Mobile Oberfläche verbessern:** Inventar, Formulare, Navigation und
   Tabellen für kleine Smartphone-Displays überarbeiten und auf dem Pixel 10
   prüfen. Ziel ist eine Bedienung ohne unnötiges horizontales Scrollen.
2. **Übersetzungen vervollständigen:** Alle sichtbaren Texte und Meldungen
   systematisch auf Deutsch, Englisch und Französisch prüfen und fehlende
   Übersetzungen ergänzen.
3. **Anfangsbestand bei der Registrierung:** Optional bereits bei der
   Instanzregistrierung einen Anfangsbestand erfassen und als nachvollziehbare
   Eröffnungsbewegung speichern. Die Bestandsbewegung soll zur Registrierung
   gehören, statt einen unvollständigen Zwischenschritt zu erzeugen.
4. **Einrichtungsassistent:** Eine einfache Einrichtung für Dockerhost,
   Bind-Adresse und Ports vorsehen. Heute werden diese Werte außerhalb der
   Anwendung in `.env` geändert und Compose muss anschließend neu gestartet
   werden.

### Weitere geplante oder noch zu entscheidende Ausbaustufen

- **NFC-Schreiben:** Nur klar definierte OpenPrintTag-Felder schreiben; vor dem
  Schreiben eine Vorschau und Sicherung anbieten und anschließend den Tag
  zurücklesen und verifizieren. Alias, Lagerort und Bestand bleiben
  Betriebsdaten in MeltStock. Automatische oder unbestätigte Schreibvorgänge
  sind nicht vorgesehen.
- **Betrieb und Sicherheit:** Anmelde- und Berechtigungskonzept, Sicherung und
  Wiederherstellung der Daten sowie nachvollziehbare Aktualisierungen und
  Migrationen planen, bevor ein Betrieb außerhalb eines vertrauenswürdigen
  lokalen Netzwerks erwogen wird.
- **Weitere NFC-Lesegeräte:** Dedizierte PC/SC-Lesegeräte können ergänzt werden,
  falls der spätere Einsatz sie erfordert. Aktuell gibt es nur Web NFC.
- **Diagnose und Wiederherstellung:** Fehler verständlicher anzeigen und
  Wiederherstellungsabläufe für Katalog, Inventar und NFC ergänzen.

Die Punkte in diesem Abschnitt sind noch nicht alle umgesetzt oder fest
terminiert. Insbesondere das Schreiben auf NFC-Tags benötigt eine gesonderte
Planung und sichere Bestätigung, bevor es freigegeben wird.

## Verbindliche Datenregeln

- Der OpenPrintTag-Standard ist maßgeblich für Material- und Instanzdaten.
- Eine `instance_uuid` identifiziert eine physische Instanz; eine NFC-UID ist
  eine andere Kennung.
- Aliase, Lagerorte und Bestandsbewegungen sind MeltStock-Betriebsdaten und
  keine zusätzlichen OpenPrintTag-Felder.
- Katalog- und Tag-Daten dürfen nicht stillschweigend mit lokalen
  Betriebsinformationen überschrieben werden.

## Referenzen

- [OpenPrintTag-Spezifikation](https://specs.openprinttag.org/#/)
- [OpenPrintTag-Generator](https://openprinttag.org/generator/)
- [Maschinenlesbare OpenPrintTag-Schemas](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/data)
- [Docker Compose](https://docs.docker.com/compose/)
