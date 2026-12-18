# meltstock

**Projektbeschreibung und Umsetzungsplan | aktueller Stand: WEB-5a**

[Deutsch](README-de.md) | [English](README-en.md) | [Français](README-fr.md)

## Vision
Browserbasierte Plattform für alle von OpenPrintTag unterstützten Verbrauchsmaterialien. Eine responsive Oberfläche orientiert sich am offiziellen Generator.

## Verbindliche Regeln
- Nur das offizielle OpenPrintTag-Datenmodell für Material- und Instanzdaten.
- `instance_uuid` identifiziert eine physische Instanz; NFC-UID ist davon getrennt.
- Menschlich lesbare Aliase und Bewegungsjournal sind separate Betriebsmetadaten.
- Filament, Resin, Pellets, Pulver und weitere spezifizierte Materialklassen.
- NFC-Reader über Capability-basierte Backends; ACR1552, weitere PC/SC-Reader, Web NFC für NDEF und ggf. native Mobile Bridge.
- Keine automatischen NFC-Wiederholungen, damit keine unbeabsichtigten Tag-Operationen ausgelöst werden.

## Dienste
| Container | Verantwortung |
|---|---|
| `web` | Gemeinsame Browseroberfläche, NFC-Orchestrierung, Codec, Recovery |
| `materials` | Offizieller Katalog, lokale Materialdaten, Schema-Validierung |
| `inventory` | Instanzen, Aliase, Lagerorte, Verbrauch und Bewegungen |

## Docker Compose
Die Weboberfläche wird standardmäßig auf allen Netzwerkschnittstellen des Dockerhosts über Port `8080` bereitgestellt. Geräte im selben Netzwerk erreichen sie unter `http://<IP-des-Dockerhosts>:8080/`. Zum Ändern der Bind-Adresse oder des Host-Ports `.env.example` nach `.env` kopieren, `MELTSTOCK_WEB_BIND_ADDRESS` und `MELTSTOCK_WEB_PORT` anpassen und `docker compose up -d` ausführen. Material- und Inventardienst bleiben intern im Docker-Netzwerk.

Die Anwendung hat noch keine Authentifizierung. Den Zugriff daher per Host-Firewall auf vertrauenswürdige Netzwerke beschränken und den Port nicht aus dem Internet weiterleiten. Für Web NFC ist zusätzlich HTTPS mit einem vertrauenswürdigen Zertifikat nötig.

## Umsetzungsplan
| Phase | Ziel |
|---|---|
| WEB-0 | Architektur und API-Grenzen dokumentieren |
| WEB-1 | Drei Docker-Dienste, interne Kommunikation und Healthchecks |
| WEB-2 | Materialkatalog und Material-API |
| WEB-3 | Lagerhaltung mit UUID-basierten Instanzen |
| WEB-4 | Responsive Oberfläche nach Generator-Vorbild |
| WEB-5 | Austauschbare NFC-Reader und lesende Funktionen |
| WEB-6 | Sichere NFC-Schreibfunktionen mit Backup und Readback |
| WEB-7 | Recovery, Diagnose, Synchronisierung |
| WEB-8 | Authentifizierung, HTTPS, Migration, Abnahme |

## Stand
Der Materialkatalog samt Such-/Detailansichten und eine dreisprachige Inventaroberfläche sind vorhanden. Der Inventardienst bietet SQLite-Persistenz, Instanzregistrierung mit Katalogvalidierung, Bewegungsverlauf sowie Alias- und Lagerortpflege. Die Inventarliste kann gefiltert werden und fasst Bestände nach Lagerort und Material zusammen. Das Inventar kann OpenPrintTag-NDEF-Datensätze mit Web NFC in unterstützten Browsern über eine sichere Verbindung lesen und dekodieren. Bereits registrierte Instanzen werden im Inventar geöffnet; neue Tags füllen das Registrierungsformular voraus. Das Lesen verändert den Tag nicht; Schreiben und dedizierte PC/SC-Reader sind noch nicht verfügbar. UI-Texte sind auf Deutsch, Englisch und Französisch verfügbar; Materialnamen und Katalogwerte bleiben in der offiziellen Quellsprache.

## References / Referenzen / Références
- [OpenPrintTag specification](https://specs.openprinttag.org/#/)
- [OpenPrintTag generator](https://openprinttag.org/generator/)
- [OpenPrintTag machine-readable schemas](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/data)
- [Docker Compose](https://docs.docker.com/compose/)
