import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
spec = importlib.util.spec_from_file_location('catalog_source', Path(__file__).with_name('prepare-catalog-source.py'))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)

class ConfigTests(unittest.TestCase):
    def test_selects_configured_default_and_named_source(self):
        source = {
            'label': 'Test catalog',
            'repository': 'https://github.com/example/catalog.git',
            'branch': 'main',
            'local_checkout': 'checkout',
            'schema_commit': 'a' * 40,
        }
        registry = {
            'format': 'meltstock-catalog-sources-v1',
            'default_source': 'corrected',
            'sources': {'official': source, 'corrected': source},
        }
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / 'sources.json'
            path.write_text(json.dumps(registry), encoding='utf-8')
            self.assertEqual(module.load_source(path, None), ('corrected', source))
            self.assertEqual(module.load_source(path, 'official'), ('official', source))

    def test_rejects_unknown_source_and_remote_host(self):
        source = {
            'label': 'Test catalog',
            'repository': 'https://example.com/catalog.git',
            'branch': 'main',
            'local_checkout': 'checkout',
            'schema_commit': 'a' * 40,
        }
        registry = {
            'format': 'meltstock-catalog-sources-v1',
            'default_source': 'custom',
            'sources': {'custom': source},
        }
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / 'sources.json'
            path.write_text(json.dumps(registry), encoding='utf-8')
            with self.assertRaises(ValueError):
                module.load_source(path, 'unknown')
            with self.assertRaises(ValueError):
                module.load_source(path, None)

    def test_missing_checkout(self):
        with self.assertRaises(ValueError):
            module.check_source({'local_checkout':'missing'}, Path('/tmp'))
