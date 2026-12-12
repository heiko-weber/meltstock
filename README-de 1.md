# OpenPrintTag Web

**Projektbeschreibung und Umsetzungsplan · Architekturentwurf WEB-0 · 12. Dezember 2026**

**🌐 Sprache:** [English](README.md) · **Deutsch** · [Français](README-fr.md)

## Vision

OpenPrintTag Web ist eine browserbasierte, auf Tablets und Desktop-Rechnern bedienbare Plattform zum Verwalten von 3D-Druck-Verbrauchsmaterialien, physischen Materialinstanzen, Lagerbeständen und NFC-Tags. Die Eingabeoberfläche orientiert sich funktional am [offiziellen OpenPrintTag-Generator](https://openprinttag.org/generator/), wird aber um Katalog, Lagerhaltung und Reader-Verwaltung erweitert. Die Anwendung wird über Docker Compose auf einem Linux-Host betrieben.

**Verbindliche Grundsätze**

1. **Kanonisches Material- und Instanzdatenmodell ist ausschließlich die [offizielle OpenPrintTag-Spezifikation](https://specs.openprinttag.org/#/).** Keine konkurrierenden Materialfelddefinitionen, selbst erfundenen Enum-IDs oder proprietären NFC-Felder.
2. Eine konkrete Verpackungs-/Materialinstanz wird über **`instance_uuid`** identifiziert. `material_uuid`, `package_uuid` und `brand_uuid` haben jeweils eigene Bedeutungen; die physische **NFC-UID ist keine `instance_uuid`**. UUIDs dürfen nur nach den offiziellen Ableitungsregeln ermittelt werden.
3. Menschlich lesbare **Aliase** sind optionale Anwendungsmetadaten, mit `instance_uuid` verknüpft, keine zweite Identität. Betriebstechnische Metadaten wie Benutzer, Audit-Ereignisse und Synchronisierungsstatus werden außerhalb des kanonischen OpenPrintTag-Datensatzes geführt.
4. Die Lagerhaltung bleibt offen für **Filament, Resin, Pellets, Pulver und weitere durch die Spezifikation abbildbare Verbrauchsmaterialien**. Die UI passt Felder an Materialklassen an.
5. NFC-Reader sind **austauschbare Backends mit gemeldeten Fähigkeiten**. Keine Annahme, dass jeder Reader Rohblöcke schreiben kann.
6. **Eine gemeinsame Weboberfläche, drei getrennte Dienste.** Die funktionierende Fyne-Version bleibt bis zur überprüften Funktionsparität als Referenz erhalten.

## Zielarchitektur

| Dienst / Container | Verantwortung | Eigene persistente Daten |
|---|---|---|
| `openprinttag-web` | Responsive UI, OpenPrintTag-Codec und Image-Generator, NFC-Orchestrierung, Reader-Auswahl, Schreiben, Readback, Recovery und Diagnose | NFC-Backups, Zielabbilder, Operationsberichte, Konfiguration |
| `openprinttag-materials` | Offiziellen Materialkatalog synchronisieren/cachen, lokale Materialdefinitionen verlustarm bearbeiten, schemaorientierte Validierung, Material-API | Materialkatalog, lokale YAML-Dokumente, Cache/Index |
| `openprinttag-inventory` | Konkrete Instanzen, Aliase, Lagerorte, Verbrauch, Bestandsbewegungen, Audit und Abgleich mit NFC | Instanzreferenzen und betriebliche Metadaten, Bewegungsjournal |

Dienste kommunizieren über versionierte interne HTTP-APIs. Kein direkter Datenbankzugriff zwischen Diensten. Zunächst getrennte SQLite-Datenhaltung für die beiden datenführenden Dienste; PostgreSQL kann später bei höherer Parallelität geprüft werden. Docker Compose definiert Netzwerke, Volumes und Abhängigkeiten. Nur die Web-/NFC-Komponente erhält Zugriff auf den PC/SC-Reader.

## Daten- und Identitätsregeln

- **Materialdefinition:** OpenPrintTag-Felder und UUIDs gemäß Spezifikation.
- **Konkrete Instanz:** `instance_uuid` als primärer fachlicher Schlüssel; Material-/Produktreferenzen über die spezifizierten UUIDs.
- **NFC-UID:** Hardwarekennung und Zuordnungshinweis, getrennt gespeichert; nicht als alleiniger Sicherheits- oder Identitätsnachweis verwenden.
- **Alias:** Optionaler lesbarer Name für die Instanz. Nicht als NFC-Feld erfinden.
- **Lagerort und Verbrauch:** Wo vorhanden, offizielle Aux-Felder wie `storage_location` und `consumed_weight` verwenden. Lagerbewegungsjournal, Zeitstempel, Benutzer und Konfliktstatus sind separate Anwendungsmetadaten.
- **Unbekannte YAML-Felder:** Beim Bearbeiten erhalten. Offizielle Feld-/Enum-Definitionen aus den maschinenlesbaren Spezifikationsdateien laden, veraltete Werte korrekt behandeln.
- **Synchronisierung:** NFC- und Inventarzustand nicht stillschweigend gegenseitig überschreiben. Abweichungen anzeigen, Änderung protokollieren und nur bestätigte Schreibresultate übernehmen.

## NFC-Backend-Konzept

Eine gemeinsame Go-Schnittstelle kapselt die Fähigkeiten und Operationen der Reader. Geplante Backends:

- **ACR1552/PC-SC auf dem Docker-Host:** Referenzbackend für ISO-15693-Blockzugriffe, Sicherheitsstatus, Readback und vollständige Initialisierung.
- **Weitere PC/SC-Reader:** Adapter nach nachgewiesener Befehls- und Geometriekompatibilität.
- **Web NFC auf kompatiblen Android-Geräten:** NDEF-basierte Lese-/Schreibfunktionen, sofern Browser, Tag und Berechtigungen dies erlauben. Web NFC bietet **keine generischen Low-Level-ISO-15693-Blockbefehle**; daher nicht automatisch gleichwertig zum ACR1552.
- **Native Mobile Bridge:** Option für Tablet-/Telefonplattformen, deren Browser die benötigten NFC-Funktionen nicht bereitstellen.
- **Datei-/Testbackend:** `.bin`-Import/Export, Simulation und automatisierte Tests.

Jedes Backend meldet `read_ndef`, `write_ndef`, `read_raw`, `write_blocks`, `security_status`, `uid`, `verify` sowie unterstützte Tagtypen. Die UI blendet nicht unterstützte Aktionen aus. Der Server serialisiert physische Reader-Operationen; Schreibvorgänge erfordern Bestätigung, Backup, UID-/Speicherprüfung, blockweisen Readback und abschließende Verifikation. Fehler führen niemals zu blindem Retry.

## Weboberfläche

Ein gemeinsames, responsives Frontend für Desktop und Touch-Tablets:

- **Dashboard:** Material- und Instanzübersicht, niedrige Bestände, Reader-Status, letzte Operationen.
- **Materials:** Suche, Filter, offizielle/lokale Definitionen, schemaorientierter Editor nach Vorbild des OpenPrintTag-Generators (Klassifikation, Grunddaten, Farbe, Tags, Druck- und Trocknungsparameter, Kennungen, Advanced).
- **Inventory / Containers:** Instanzen über UUID, Aliase, Lagerorte, Verbrauch, Status und Bewegungsverlauf; keine Filament-only-Annahmen.
- **NFC Tags:** Reader auswählen, erkennen, dekodieren, erzeugen, initialisieren, überschreiben, Aux aktualisieren, Fortschritt, Recovery und Diagnose.
- **Settings:** Schema-Version, Katalogquellen, Readerfähigkeiten, Zugriffsschutz, Diagnose.

Detaillierte Block-Schreibpläne sind standardmäßig verborgen und nur im Debug-Modus sichtbar. Die UI orientiert sich an Konzept und Informationsstruktur des offiziellen Generators, nicht an einer ungeprüften Übernahme seines Quellcodes oder Designs.

## Vorgeschlagene interne API-Grenzen

Diese Routen sind **Entwürfe**, keine bereits implementierten Endpunkte:

| Materialdienst | Inventardienst | Web-/NFC-Dienst |
|---|---|---|
| `GET /api/v1/materials` | `GET /api/v1/instances` | `GET /api/v1/readers` |
| `GET /api/v1/materials/{uuid}` | `GET /api/v1/instances/{uuid}` | `POST /api/v1/nfc/read` |
| `POST /api/v1/materials` | `POST /api/v1/instances` | `POST /api/v1/nfc/generate` |
| `PUT /api/v1/materials/{uuid}` | `POST /api/v1/instances/{uuid}/movements` | `POST /api/v1/nfc/operations` |
| `GET /api/v1/schema` | `GET /api/v1/locations` | `GET /api/v1/nfc/operations/{id}` |

Versionierte DTOs verwenden offizielle OpenPrintTag-Felder; betriebliche Metadaten werden klar getrennt. Schreiboperationen benötigen Idempotenz-/Operationskennungen, Zugriffskontrolle und eine exklusive Reader-Sperre.

## Umsetzung in überprüfbaren Phasen

| Phase | Lieferergebnis | Abnahmekriterium |
|---|---|---|
| **WEB-0** | Architektur, Datenverantwortung, UUID-/Aliasregeln, NFC-Capability-Vertrag und API-Entwürfe | Schnittstellen und Grenzen dokumentiert |
| **WEB-1** | Docker-Compose-Grundgerüst mit drei Diensten, Healthchecks, Volumes und Basis-HTTP-Server | Alle Dienste starten und kommunizieren intern |
| **WEB-2** | Materialdienst mit Schema-Loader, offiziellem Cache, verlustarmer YAML-Verarbeitung und API | Referenzmaterialien lesbar; unbekannte Felder bleiben erhalten |
| **WEB-3** | Inventardienst für Materialinstanzen, Aliase, Lagerorte und Bewegungsjournal | Mehrere Instanzen desselben Materials, auch Nicht-Filament, verwaltbar |
| **WEB-4** | Responsive UI nach Generator-Vorbild, Material- und Inventaransichten | Desktop-/Tablet-Workflows ohne Fyne |
| **WEB-5** | Reader-Abstraktion, ACR1552/PC-SC-Backend, NDEF-/Datei-Backends | Readerfähigkeiten sichtbar; lesende Tests erfolgreich |
| **WEB-6** | Sichere Initialisierung, Überschreiben, Aux-Update, Fortschritt | Exklusive Operation, Backup, Readback, unabhängige Verifikation |
| **WEB-7** | Recovery, Diagnoseexport, Inventar-/NFC-Abgleich | Fehlerfälle klassifiziert; kein automatischer Retry |
| **WEB-8** | Zugriffsschutz, HTTPS, Migration, Integrationstests und Tablet-Abnahme | Datenpersistenz, Sicherheit und Funktionsparität bestätigt |

Jede Phase wird einzeln gebaut und lokal auf `tingeltangelbob` getestet, bevor die nächste beginnt. Die bestehende Go-/Fyne-Anwendung bleibt während der Migration funktionsfähig.

## Aktueller Ausgangspunkt (bereits nachgewiesen)

Die bestehende Go-Anwendung besitzt Codec, Materialverwaltung, schemaorientierte YAML-Bausteine, NFC-Image-Generator, ACR1552-Lese-/Schreibzugriff, Sicherheitsbestätigungen, Block-Readback, Recovery und Diagnose. Ein jungfräulicher 320-Byte-ISO-15693-Tag wurde über Fyne initialisiert und unabhängig bytegenau verifiziert; ein bestehender Tag wurde ebenfalls erfolgreich überschrieben. **Die Docker-Webplattform und die drei APIs sind dagegen noch nicht implementiert.**

## Risiken und offene Entscheidungen

- Containerzugriff auf `pcscd`-Socket, Berechtigungen und Reader-Reconnect auf Linux verifizieren.
- Web NFC pro Browser/Tag testen; NDEF-Zugriff nicht mit Rohblockzugriff verwechseln.
- Offizielle UUID-Ableitung, Identitätskonflikte und Migration bestehender lokaler Materialien konkretisieren.
- Synchronisationsregeln bei abweichendem Tag-/Inventarverbrauch definieren.
- Zugangsschutz und HTTPS vor Freigabe schreibender APIs im LAN einführen.
- Datenbank-Backups, Wiederherstellung, Audit-Aufbewahrung und Schema-Upgrades festlegen.
- Quelle und Lizenzbedingungen des Generator-Designs respektieren; nur das Bedienkonzept als Orientierung nutzen.

## Referenzen

- [Offizielle OpenPrintTag-Spezifikation](https://specs.openprinttag.org/#/)
- [OpenPrintTag Generator](https://openprinttag.org/generator/)
- [Maschinenlesbare OpenPrintTag-Definitionen](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/data)
- [OpenPrintTag-Referenzwerkzeuge](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/utils)
- [Docker Compose](https://docs.docker.com/compose/)
- [Web NFC API und Einschränkungen](https://developer.mozilla.org/en-US/docs/Web/API/Web_NFC_API)
