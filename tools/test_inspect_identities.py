import importlib.util
import tempfile
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location('inspect_identities', Path(__file__).with_name('inspect-identities.py'))
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)

class IdentityAuditTests(unittest.TestCase):
    def test_explicit_uuid_only(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            for name in mod.ENTITY_DIRS:
                (root / name).mkdir()
            (root / 'materials' / 'a.yaml').write_text('name: Sample\nmaterial_uuid: 123e4567-e89b-42d3-a456-426614174000\ntags: [matte, silk]\n')
            (root / 'materials' / 'b.yaml').write_text('name: Without UUID\n')
            result = mod.inspect(root)
            self.assertEqual(result['entities']['materials']['count'], 2)
            self.assertEqual(result['entities']['materials']['top_level_keys']['tags'], 1)
            self.assertEqual(result['entities']['materials']['explicit_uuid_field_counts'], {'material_uuid': 1})
            self.assertEqual(len(result['entities']['materials']['sample_paths_without_explicit_uuid']), 1)
    def test_invalid_yaml_rejected(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            for name in mod.ENTITY_DIRS:
                (root / name).mkdir()
            (root / 'materials' / 'bad.yaml').write_text('- not a mapping\n')
            with self.assertRaises(ValueError): mod.inspect(root)
