import hashlib
import json
from pathlib import Path
import tempfile
import unittest
import importlib.util

spec = importlib.util.spec_from_file_location('catalog_switch', Path(__file__).with_name('catalog-switch.py'))
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)

class SwitchTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = Path(self.tmp.name)
    def tearDown(self):
        self.tmp.cleanup()
    def make_snapshot(self, name, data):
        path = self.root / name
        file = path / 'data' / 'materials' / 'sample.yaml'
        file.parent.mkdir(parents=True)
        file.write_bytes(data)
        counts = {entity: 0 for entity in mod.ENTITIES}
        counts['materials'] = 1
        (path / 'manifest.json').write_text(json.dumps({
            'format': 'meltstock-catalog-snapshot-v1', 'validation': 'official-validator-passed',
            'counts': counts, 'total_files': 1,
            'files': [{'path':'materials/sample.yaml', 'entity':'materials', 'bytes':len(data),
                       'sha256':hashlib.sha256(data).hexdigest()}]
        }))
        return file
    def test_activation_and_rollback(self):
        self.make_snapshot('first', b'name: first\n')
        self.make_snapshot('second', b'name: second\n')
        self.assertEqual(mod.activate(self.root, 'first'), (None, 'first'))
        self.assertEqual(mod.activate(self.root, 'second'), ('first', 'second'))
        self.assertEqual(mod.pointer(self.root, 'current'), 'second')
        self.assertEqual(mod.rollback(self.root), ('second', 'first'))
        self.assertEqual(mod.pointer(self.root, 'current'), 'first')
    def test_tamper_does_not_switch(self):
        self.make_snapshot('good', b'name: first\n')
        bad = self.make_snapshot('bad', b'name: second\n')
        mod.activate(self.root, 'good')
        bad.write_bytes(b'corrupted')
        with self.assertRaises(ValueError): mod.activate(self.root, 'bad')
        self.assertEqual(mod.pointer(self.root, 'current'), 'good')
    def test_unsafe_name(self):
        with self.assertRaises(ValueError): mod.snapshot(self.root, '../escape')
