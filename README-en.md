# meltstock

**Project description and roadmap | current status: WEB-3a.2d**

[Deutsch](README-de.md) | [English](README-en.md) | [Français](README-fr.md)

## Vision
Browser-based platform for all consumables supported by OpenPrintTag, with a responsive interface inspired by the official generator.

## Binding principles
- The official OpenPrintTag specification is the sole canonical material/instance data model.
- `instance_uuid` identifies a physical instance; the NFC UID is separate.
- Human-readable aliases and movement journals are separate operational metadata.
- Support filament, resin, pellets, powder, and other specified material classes.
- Capability-driven NFC backends: ACR1552, other PC/SC readers, Web NFC for NDEF, and potentially a native mobile bridge.
- No automatic NFC retry. Keep the Fyne application working during migration.

## Services
| Container | Responsibility |
|---|---|
| `web` | Unified browser UI, NFC orchestration, codec, recovery |
| `materials` | Official catalog, local material data, schema validation |
| `inventory` | Instances, aliases, locations, consumption, movements |

## Delivery roadmap
| Phase | Goal |
|---|---|
| WEB-0 | Document architecture and API boundaries |
| WEB-1 | Three Docker services, internal communication and health checks |
| WEB-2 | Material catalog and material API |
| WEB-3 | UUID-based inventory of material instances |
| WEB-4 | Responsive generator-inspired UI |
| WEB-5 | Interchangeable NFC readers and read-only functions |
| WEB-6 | Safe NFC writing with backup and readback |
| WEB-7 | Recovery, diagnostics, synchronization |
| WEB-8 | Authentication, HTTPS, migration and acceptance |

## Current status
The materials catalog and its search/detail views, plus a trilingual inventory UI, are available. The inventory service has SQLite persistence, read-only instance endpoints, and registration that checks instance UUIDs and validates material and package UUIDs against the active catalog. Stock movements and NFC features are still missing. UI text is available in German, English, and French; material names and catalog values remain in their official source language. The existing Fyne application remains separate.

## References / Referenzen / Références
- [OpenPrintTag specification](https://specs.openprinttag.org/#/)
- [OpenPrintTag generator](https://openprinttag.org/generator/)
- [OpenPrintTag machine-readable schemas](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/data)
- [Docker Compose](https://docs.docker.com/compose/)
