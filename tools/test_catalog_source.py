import importlib.util
from pathlib import Path
import unittest
spec = importlib.util.spec_from_file_location('catalog_source', Path(__file__).with_name('prepare-catalog-source.py'))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)

class ConfigTests(unittest.TestCase):
    def test_bad_format(self):
        with self.assertRaises(ValueError):
            module.check_source({'format': 'wrong'}, Path('/tmp'))
    def test_missing_checkout(self):
        with self.assertRaises(ValueError):
            module.check_source({'format':'meltstock-catalog-source-v1','local_checkout':'missing'}, Path('/tmp'))
