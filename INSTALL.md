# WEB-2d Python virtual environment fix

Cause: `Path.resolve()` followed the `.venv/bin/python` symlink to `/usr/bin/python3.13`, discarding the virtual environment context when launching `prepare-catalog.py`. This patch changes only that executable path handling; it does not alter catalog data, Docker, or Git.

From meltstock project root:

```bash
unzip meltstock-WEB-2d-venv-fix.zip
```

```bash
python3 tools/fix-venv-path.py
```

```bash
bash test.sh
```

Then retry the snapshot preparation:

```bash
python3 tools/prepare-catalog-source.py --prepare --out catalog-snapshots/catalog-rosa3d-cleaned
```

The earlier failure happened before snapshot publication; the command refuses an existing destination, so check for it if needed. The running catalog remains unchanged.
