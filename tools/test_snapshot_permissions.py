import importlib.util
import json
from pathlib import Path
import tempfile
import unittest

spec = importlib.util.spec_from_file_location('snapperms', Path(__file__).with_name('snapshot-permissions.py'))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)

class SnapshotPermissionTests(unittest.TestCase):
    def test_audit_then_apply(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp) / 'catalog'
            root.mkdir()
            (root / 'manifest.json').write_text(json.dumps({'format':'meltstock-catalog-snapshot-v1'}))
            (root / 'data').mkdir()
            root.chmod(0o700)
            (root / 'data').chmod(0o700)
            self.assertEqual(len(module.audit(root)), 2)
            self.assertEqual(len(module.audit(root, True)), 2)
            self.assertEqual(module.audit(root), [])
            self.assertEqual(root.stat().st_mode & 0o777, 0o705)
    def test_rejects_writable_directory(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp) / 'catalog'
            root.mkdir()
            (root / 'manifest.json').write_text(json.dumps({'format':'meltstock-catalog-snapshot-v1'}))
            root.chmod(0o777)
            with self.assertRaises(ValueError): module.audit(root)
