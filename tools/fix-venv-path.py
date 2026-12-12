#!/usr/bin/env python3
from pathlib import Path
p=Path('tools/prepare-catalog-source.py')
s=p.read_text()
old='interpreter = (project / args.python).resolve()'
new='interpreter = project / args.python'
if s.count(old)==1:
 p.write_text(s.replace(old,new))
 print('Fixed: preserve venv executable path (do not resolve symlink).')
elif new in s:
 print('Already fixed.')
else:
 raise SystemExit('Expected source line not found; no files changed.')
