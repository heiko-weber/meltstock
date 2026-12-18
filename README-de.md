# meltstock

**Projektbeschreibung und Umsetzungsplan | aktueller Stand: WEB-3a.2d**

[Deutsch](README-de.md) | [English](README-en.md) | [Français](README-fr.md)

## Vision
Browserbasierte Plattform für alle von OpenPrintTag unterstützten Verbrauchsmaterialien. Eine responsive Oberfläche orientiert sich am offiziellen Generator.

## Verbindliche Regeln
- Nur das offizielle OpenPrintTag-Datenmodell für Material- und Instanzdaten.
- `instance_uuid` identifiziert eine physische Instanz; NFC-UID ist davon getrennt.
- Menschlich lesbare Aliase und Bewegungsjournal sind separate Betriebsmetadaten.
- Filament, Resin, Pellets, Pulver und weitere spezifizierte Materialklassen.
- NFC-Reader über Capability-basierte Backends; ACR1552, weitere PC/SC-Reader, Web NFC für NDEF und ggf. native Mobile Bridge.
- Kein automatischer NFC-Retry. Fyne bleibt während der Migration funktionsfähig.

## Dienste
| Container | Verantwortung |
|---|---|
| `web` | Gemeinsame Browseroberfläche, NFC-Orchestrierung, Codec, Recovery |
| `materials` | Offizieller Katalog, lokale Materialdaten, Schema-Validierung |
| `inventory` | Instanzen, Aliase, Lagerorte, Verbrauch und Bewegungen |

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
Der Materialkatalog samt Such-/Detailansichten und eine dreisprachige Inventaroberfläche sind vorhanden. Der Inventardienst bietet SQLite-Persistenz, lesende Instanz-Endpunkte und eine Registrierung, die Instanz-UUIDs prüft sowie Material- und Paket-UUIDs gegen den aktiven Katalog validiert. Bewegungen und NFC-Funktionen fehlen noch. UI-Texte sind auf Deutsch, Englisch und Französisch verfügbar; Materialnamen und Katalogwerte bleiben in der offiziellen Quellsprache. Die vorhandene Fyne-Version bleibt separat erhalten.

## References / Referenzen / Références
- [OpenPrintTag specification](https://specs.openprinttag.org/#/)
- [OpenPrintTag generator](https://openprinttag.org/generator/)
- [OpenPrintTag machine-readable schemas](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/data)
- [Docker Compose](https://docs.docker.com/compose/)
