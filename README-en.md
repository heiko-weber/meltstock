# meltstock

**Project description and roadmap | current status: WEB-5a**

[Deutsch](README-de.md) | [English](README-en.md) | [Français](README-fr.md)

## Vision
Browser-based platform for all consumables supported by OpenPrintTag, with a responsive interface inspired by the official generator.

## Binding principles
- The official OpenPrintTag specification is the sole canonical material/instance data model.
- `instance_uuid` identifies a physical instance; the NFC UID is separate.
- Human-readable aliases and movement journals are separate operational metadata.
- Support filament, resin, pellets, powder, and other specified material classes.
- Capability-driven NFC backends: ACR1552, other PC/SC readers, Web NFC for NDEF, and potentially a native mobile bridge.
- No automatic NFC retries, to avoid unintended tag operations.

## Services
| Container | Responsibility |
|---|---|
| `web` | Unified browser UI, NFC orchestration, codec, recovery |
| `materials` | Official catalog, local material data, schema validation |
| `inventory` | Instances, aliases, locations, consumption, movements |

## Docker Compose
The web UI is published on all Docker host network interfaces on port `8080` by default. Devices on the same network can open `http://<docker-host-ip>:8080/`. Copy `.env.example` to `.env` before starting Compose; it selects the catalog, search, UUID and details overlays for this deployment. The selected catalog snapshot and its generated index files must be present. Change the bind address or host port in `.env`, then run `docker compose up -d`. The materials and inventory services remain internal to Docker.

An HTTPS endpoint is also available at `https://<MELTSTOCK_HTTPS_NAME>/` using Caddy's local CA. Export its public root certificate with `docker compose cp https:/data/caddy/pki/authorities/local/root.crt ./meltstock-root-ca.crt`, then install that file as a trusted CA certificate on each device; this removes browser certificate warnings and enables Web NFC. The HTTPS name and host port are configurable through `.env`. Never distribute Caddy's private `root.key`.

The application does not yet have authentication. Restrict access to trusted networks with the host firewall and do not forward these ports from the internet.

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
The materials catalog and its search/detail views, plus a trilingual inventory UI, are available. The inventory service has SQLite persistence, catalog-validated registration, stock movements, and per-instance aliases and locations. The inventory list is filterable and summarizes stock by location and material. The inventory can read and decode OpenPrintTag NDEF records through Web NFC in supported browsers and secure contexts. Existing instances open in the inventory; new tags prefill instance registration. Reading does not change the tag; writing and dedicated PC/SC readers are not available yet. UI text is available in German, English, and French; material names and catalog values remain in their official source language.

## References / Referenzen / Références
- [OpenPrintTag specification](https://specs.openprinttag.org/#/)
- [OpenPrintTag generator](https://openprinttag.org/generator/)
- [OpenPrintTag machine-readable schemas](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/data)
- [Docker Compose](https://docs.docker.com/compose/)
