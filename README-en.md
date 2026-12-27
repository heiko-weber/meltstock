# MeltStock

**Project overview, current capabilities and roadmap (as of December 18, 2026)**

[Deutsch](README-de.md) | [English](README-en.md) | [Français](README-fr.md)

## Project goal

MeltStock aims to simplify the management of 3D-printing materials and their
physical spools, bottles, or other packages. The official
[OpenPrintTag specification](https://specs.openprinttag.org/#/) is the basis for
material and instance identifiers. MeltStock adds operational information
such as location, alias, and stock movements without conflating it with NFC or
catalog data.

## What MeltStock can do today

### Materials catalog

- Display materials from a locally supplied OpenPrintTag catalog.
- Search by material name and manufacturer, and filter by class, type, and tags.
- Show manufacturer suggestions while searching.
- View material details and official identifiers.
- Look up material, brand, and package UUIDs for registration.
- Keep catalog data read-only; changes to the official catalog are not made in
  MeltStock.

### Inventory and stock

- Register physical material instances with an official `instance_uuid`.
- Select the associated material and optionally provide a `package_uuid`.
  Material and package UUIDs are validated against the active catalog.
- Maintain aliases and storage locations as local operational metadata.
- Add or subtract stock in grams using movements. Every movement requires a
  reason and receives a timestamp.
- View an instance's movement history and balance. Movements that would make
  the balance negative are rejected.
- Filter inventory by search term and location, browse it page by page, and
  export the filtered inventory as CSV.
- Summarize stock by material and location.

New instances currently start at **0 g**. Any opening stock is entered afterward
as a separate stock movement.

### NFC

- Read and decode OpenPrintTag NDEF data with Web NFC on supported devices and
  browsers.
- Find and highlight an already registered instance in the inventory using its
  `instance_uuid`.
- Prefill the registration form with data read from a new tag.
- Reading does not change the tag. MeltStock does **not** write to NFC tags yet.

An NFC UID is not the same as an OpenPrintTag `instance_uuid`. Web NFC requires a
secure browser connection over HTTPS. The local MeltStock certificate must
also be installed as trusted on the phone.

### Interface and languages

- A dashboard links to the materials catalog and inventory.
- The interface provides a compact language selector for German, English, and
  French.
- The translation of the entire interface has not yet been fully reviewed;
  some visible strings may still be missing. Material names and catalog values
  remain in the language of the official source data.
- Responsive styling is already in place, but the experience on small screens
  still needs work, especially in the inventory with its wide tables and forms.

## Architecture and operation

MeltStock consists of three Go services:

| Service | Responsibility |
|---|---|
| `web` | Dashboard, catalog and inventory UI, and internal API proxying |
| `materials` | Read-only catalog, search, details, and UUID lookup functions |
| `inventory` | Instances, local metadata, stock, and movement history in SQLite |

Docker Compose runs the services. By default, the web UI is available on the
local network at `http://<docker-host-ip>:8080/`; the bind address and port can
be changed in `.env`. Caddy also provides HTTPS using a local certificate
authority. The HTTPS address and port are configurable as well.

The three MeltStock containers are published to GitHub Container Registry
(GHCR) for every version tag matching `v*`. To run the prebuilt images, copy
`.env.example` to `.env`, set `MELTSTOCK_IMAGE_TAG` to a version such as
`v0.1.0`, and start the services:

```sh
docker compose pull
docker compose up -d --no-build
```

`latest` is the default. To build from the local checkout instead, run
`docker compose up -d --build`. The images contain only the services; the
active catalog snapshot and its index files must still be present on the Docker
host. GitHub creates newly published container packages as private. To allow
public pulls, after the first workflow run change `meltstock-web`,
`meltstock-materials`, and `meltstock-inventory` under **Packages → Package
settings → Change visibility → Public**. GitHub does not allow changing a
public package back to private.

If older images have already created root-owned `/data` volumes and the
services fail with `permission denied`, correct the volume directory owners
without deleting data:

```sh
docker run --rm --user 0 --volumes-from meltstock-inventory-1 --entrypoint sh ghcr.io/heiko-weber/meltstock-inventory:latest -c 'chown app:app /data'
docker run --rm --user 0 --volumes-from meltstock-materials-1 --entrypoint sh ghcr.io/heiko-weber/meltstock-materials:latest -c 'chown app:app /data'
docker compose up -d
```

These commands change only the volume root directories, not the ownership of
existing files.

The selected catalog overlay, active catalog snapshot, and generated index
files must be available on the Docker host. Export the public root certificate
with the command below and install it on the phone as a trusted certificate
authority:

```sh
docker compose cp https:/data/caddy/pki/authorities/local/root.crt ./meltstock-root-ca.crt
```

### Updating the catalog

Catalog updates use a maintenance tool on the Docker host, not the web UI. The
source registry in `config/catalog-sources.json` lets you choose the official
OpenPrintTag catalog (`official`) or the corrected version
(`rosa3d-corrected`); the corrected version is the default. This preview checks
the existing local checkout without fetching changes or creating a snapshot:

```sh
python3 tools/prepare-catalog-source.py --source official
```

To update, fast-forward the selected clean checkout and create a validated,
inactive snapshot:

```sh
python3 tools/prepare-catalog-source.py --source official --fetch --prepare
```

Replace `official` with `rosa3d-corrected` to use the corrected source. The tool
refuses schema changes and checkouts that cannot be fast-forwarded. After
reviewing the snapshot, replace `NAME` with the name printed by the tool:

```sh
python3 tools/catalog-switch.py verify --name NAME
python3 tools/catalog-switch.py activate --name NAME
docker compose up -d --force-recreate materials
```

To roll back, recreate the service after switching back:

```sh
python3 tools/catalog-switch.py rollback
docker compose up -d --force-recreate materials
```

Never share the certificate authority's private key (`root.key`). MeltStock
currently has no authentication or role management. Restrict access to a
trusted network; do not expose these ports to the public internet.

## What remains to be built

### Next steps

1. **Improve the mobile UI:** Adapt the inventory, forms, navigation, and tables
   for small phone screens and test on the Pixel 10. The goal is to avoid
   unnecessary horizontal scrolling.
2. **Complete translations:** Systematically review all visible text and
   messages in German, English, and French, and add any missing translations.
3. **Opening stock during registration:** Optionally enter an opening quantity
   while registering an instance and store it as a traceable opening movement.
   The movement should be part of registration rather than an incomplete
   intermediate step.
4. **Setup assistant:** Provide a simple setup flow for the Docker host, bind
   address, and ports. Today these values are changed outside the application
   in `.env`, after which Compose must be restarted.

### Further planned or undecided improvements

- **NFC writing:** Write only clearly defined OpenPrintTag fields; provide a
  preview and backup before writing, then read the tag back and verify it.
  Aliases, locations, and stock remain MeltStock operational data. Automatic
  or unconfirmed writes are not planned.
- **Operations and security:** Plan authentication and authorization, data
  backup and restoration, and traceable updates and migrations before
  considering operation outside a trusted local network.
- **Additional NFC readers:** Dedicated PC/SC readers may be added if future
  use cases require them. Web NFC is the only reader currently available.
- **Diagnostics and recovery:** Improve error messages and add recovery
  procedures for the catalog, inventory, and NFC.

Not all items in this section are implemented or scheduled. NFC writing in
particular requires separate planning and explicit safeguards before release.

## Data rules

- The OpenPrintTag specification is authoritative for material and instance
  data.
- An `instance_uuid` identifies a physical instance; an NFC UID is a different
  identifier.
- Aliases, locations, and stock movements are MeltStock operational data, not
  additional OpenPrintTag fields.
- Catalog and tag data must never be silently overwritten with local
  operational information.

## References

- [OpenPrintTag specification](https://specs.openprinttag.org/#/)
- [OpenPrintTag generator](https://openprinttag.org/generator/)
- [Machine-readable OpenPrintTag schemas](https://github.com/OpenPrintTag/openprinttag-specification/tree/main/data)
- [Docker Compose](https://docs.docker.com/compose/)
