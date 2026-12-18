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
        database_commit = 'a' * 40
        counts = {entity: 0 for entity in mod.ENTITIES}
        counts['materials'] = 1
        (path / 'manifest.json').write_text(json.dumps({
            'format': 'meltstock-catalog-snapshot-v1', 'validation': 'official-validator-passed',
            'database_git_commit': database_commit, 'counts': counts, 'total_files': 1,
            'files': [{'path':'materials/sample.yaml', 'entity':'materials', 'bytes':len(data),
                       'sha256':hashlib.sha256(data).hexdigest()}]
        }))
        indexes = path / 'indexes'
        indexes.mkdir()
        material_uuid = '123e4567-e89b-42d3-a456-426614174000'
        uuid_data = {
            'format': 'meltstock-catalog-index-v1',
            'active': [{'entity': 'materials', 'uuid': material_uuid}],
        }
        uuid_bytes = json.dumps(uuid_data).encode()
        search_data = {
            'format': 'meltstock-material-search-v1',
            'database_git_commit': database_commit,
            'uuid_index_sha256': hashlib.sha256(uuid_bytes).hexdigest(),
            'count': 1,
            'items': [{'uuid': material_uuid}],
        }
        details_data = {
            'format': 'meltstock-material-details-v1',
            'count': 1,
            'records': {material_uuid: {}},
        }
        index_files = {
            'material-uuid-index.json': uuid_bytes,
            'material-search-index.json': json.dumps(search_data).encode(),
            'material-details-index.json': json.dumps(details_data).encode(),
        }
        manifest_files = {}
        for filename, payload in index_files.items():
            (indexes / filename).write_bytes(payload)
            manifest_files[filename] = {'bytes': len(payload), 'sha256': hashlib.sha256(payload).hexdigest()}
        (indexes / 'manifest.json').write_text(json.dumps({
            'format': 'meltstock-derived-indexes-v1',
            'database_git_commit': database_commit,
            'files': manifest_files,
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
    def test_tampered_derived_index_does_not_switch(self):
        self.make_snapshot('good', b'name: first\n')
        self.make_snapshot('bad', b'name: second\n')
        mod.activate(self.root, 'good')
        (self.root / 'bad' / 'indexes' / 'material-search-index.json').write_text('{}')
        with self.assertRaises(ValueError):
            mod.activate(self.root, 'bad')
        self.assertEqual(mod.pointer(self.root, 'current'), 'good')
    def test_malformed_derived_index_does_not_switch(self):
        self.make_snapshot('good', b'name: first\n')
        self.make_snapshot('bad', b'name: second\n')
        mod.activate(self.root, 'good')
        index = self.root / 'bad' / 'indexes' / 'material-search-index.json'
        payload = b'[]'
        index.write_bytes(payload)
        manifest_path = self.root / 'bad' / 'indexes' / 'manifest.json'
        manifest = json.loads(manifest_path.read_text())
        manifest['files'][index.name] = {
            'bytes': len(payload),
            'sha256': hashlib.sha256(payload).hexdigest(),
        }
        manifest_path.write_text(json.dumps(manifest))
        with self.assertRaises(ValueError):
            mod.activate(self.root, 'bad')
        self.assertEqual(mod.pointer(self.root, 'current'), 'good')
    def test_unsafe_name(self):
        with self.assertRaises(ValueError): mod.snapshot(self.root, '../escape')
