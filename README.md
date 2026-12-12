# MeltStock

**3D Printing Material Management · OpenPrintTag Web architecture and implementation roadmap · WEB-0 · December 12, 2026**

**🌐 Language:** **English** · [Deutsch](README-de.md) · [Français](README-fr.md)

---

## Overview

MeltStock is a planned browser-based platform for managing 3D printing consumables, physical material instances, inventory and NFC tags. Its interface is intended for desktop and tablet use, with deployment through Docker Compose on a Linux host.

The project uses the [official OpenPrintTag specification](https://specs.openprinttag.org/#/) as its canonical model for materials and instances. It aims to support filaments, resins, pellets, powders and other consumables represented by that specification, without inventing proprietary NFC material fields.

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

## Roadmap and detailed design

The full WEB-0 architecture and implementation roadmap is currently documented in:

- [Deutsch: Projektbeschreibung und Umsetzungsplan](README-de.md)
- [Français : description du projet et feuille de route](README-fr.md)

These documents cover the NFC backend, web interface, internal APIs, verifiable implementation phases, current baseline, risks and open decisions.

## References

- [OpenPrintTag specification](https://specs.openprinttag.org/#/)
- [Official OpenPrintTag generator](https://openprinttag.org/generator/)
