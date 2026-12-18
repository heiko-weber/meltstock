# meltstock WEB-3a.2d: validated instance registration

The inventory service now supports:

- `GET /api/v1/instances?limit=25&offset=0`
- `GET /api/v1/instances/{instance_uuid}`
- `POST /api/v1/instances`
- `PUT /api/v1/instances/{instance_uuid}/metadata`
- `GET /api/v1/instances/{instance_uuid}/movements?limit=25&offset=0`
- `POST /api/v1/instances/{instance_uuid}/movements`

Registration requires an official-format `instance_uuid` and a `material_uuid`
that resolves to one active material in the catalog. Unknown materials are
rejected, ambiguous catalog UUIDs return a conflict, and catalog outages do not
permit registration. An optional `package_uuid` must also resolve to one active
material package. NFC UIDs are not accepted as instance IDs.

Each registered instance starts at `0 g`. Record opening stock as a separate
movement. Positive `delta_grams` adds stock; negative values consume stock.
Every movement requires a reason and receives a server timestamp. Movements are
append-only, and a request that would take an instance below `0 g` is rejected.
The current balance is calculated from the sum of its movements.

Instance metadata is separate from the official catalog identity. The metadata
endpoint replaces both `alias` and `location_label`; send an empty string to
clear either value. Both labels are trimmed and limited to 120 characters.
Locations are simple free-form labels, for example `Shelf A-3`.

Example movement request:

```json
{
  "delta_grams": 750.5,
  "reason": "opening stock"
}
```

Example request:

```json
{
  "instance_uuid": "123e4567-e89b-42d3-a456-426614174000",
  "material_uuid": "123e4567-e89b-42d3-a456-426614174001",
  "package_uuid": null
}
```

Run the local tests with `go test ./...` and validate the Compose setup with
`docker compose config -q`. The tests use temporary databases and do not touch
production inventory data.

The UUID index is generated data and is intentionally not tracked in Git. Before
deploying this change, regenerate it from the active catalog snapshot with
`tools/catalog-exclusions.py` and recreate the `materials` container so its
read-only bind mount includes material-package UUIDs. Ambiguous package UUIDs
remain excluded from active lookups.

The inventory UI is available at `/inventory`, with instance registration,
local aliases and locations, stock movements and movement history in German,
English and French. The dashboard links to both materials and inventory.
Existing material catalog labels and detail text are also localized; material
names and catalog values remain in their official source language.
