# MeltStock

**3D Printing Material Management · OpenPrintTag Web architecture and implementation roadmap · WEB-5a · December 18, 2026**

**🌐 Language:** **English** · [Deutsch](README-de.md) · [Français](README-fr.md)

---

## Overview

MeltStock is a planned browser-based platform for managing 3D printing consumables, physical material instances, inventory and NFC tags. Its interface is intended for desktop and tablet use, with deployment through Docker Compose on a Linux host.

The project uses the [official OpenPrintTag specification](https://specs.openprinttag.org/#/) as its canonical model for materials and instances. It aims to support filaments, resins, pellets, powders and other consumables represented by that specification, without inventing proprietary NFC material fields.

## Docker Compose

The web UI is published on all Docker host interfaces at port `8080` by default. From a device on the same network, open `http://<docker-host-ip>:8080/`. Copy `.env.example` to `.env` before running Compose; it selects the catalog, search, UUID and detail overlays used by this deployment. The selected catalog snapshot and its generated index files must be present. Change the bind address or host port in `.env`, then run `docker compose up -d`. The materials and inventory services remain internal to Docker.

An HTTPS endpoint is also provided at `https://<MELTSTOCK_HTTPS_NAME>/` using Caddy's local CA. Export its public root certificate with `docker compose cp https:/data/caddy/pki/authorities/local/root.crt ./meltstock-root-ca.crt`, then install that file as a trusted CA certificate on each device to avoid browser certificate warnings and enable Web NFC. The HTTPS name and host port are configurable through `.env`. Never distribute Caddy's private `root.key`.

The application does not yet have authentication. Restrict access to trusted networks with the host firewall and do not forward these ports from the internet.

## Planned architecture

- **Web and NFC service:** Responsive interface, OpenPrintTag encoding and decoding, reader selection, writing, verification, recovery and diagnostics.
- **Materials service:** Official material catalog synchronization and cache, editing of local material definitions, schema validation and material API.
- **Inventory service:** Physical instances, aliases, locations, consumption, stock movements, audit records and NFC reconciliation.

The services are designed to communicate through versioned internal HTTP APIs, with independent persistent data stores. NFC readers are treated as interchangeable backends with explicitly reported capabilities.

## Data and identity

- `instance_uuid` identifies a physical material or package instance.
- `material_uuid`, `package_uuid` and `brand_uuid` serve separate purposes under the official specification.
- A physical NFC UID is **not** an `instance_uuid`.
- Human-readable aliases and operational audit information remain application metadata, outside the canonical OpenPrintTag record.

## Current status

The materials catalog has search and detail views, and the dashboard links to a trilingual inventory UI. Inventory persists in SQLite and supports catalog-validated instance registration, stock movements, per-instance aliases and locations, filtering, and summaries by location and material. The inventory can read OpenPrintTag NDEF records through Web NFC on supported browsers in secure contexts and decode the payload. Scans open an existing inventory instance or prefill registration for a new one. Reading is read-only; tag writing and dedicated PC/SC reader backends are not available yet. UI text is available in German, English, and French; official catalog values remain in their source language.

## Roadmap and detailed design

The full WEB-0 architecture and implementation roadmap is currently documented in:

- [Deutsch: Projektbeschreibung und Umsetzungsplan](README-de.md)
- [Français : description du projet et feuille de route](README-fr.md)

These documents cover the NFC backend, web interface, internal APIs, verifiable implementation phases, current baseline, risks and open decisions.

## References

- [OpenPrintTag specification](https://specs.openprinttag.org/#/)
- [Official OpenPrintTag generator](https://openprinttag.org/generator/)
