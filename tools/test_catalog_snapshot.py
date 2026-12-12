import unittest, pathlib, importlib.util
P=pathlib.Path(__file__).with_name('prepare-catalog.py')
spec=importlib.util.spec_from_file_location('catalogprep',P)
m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
class TestSnapshot(unittest.TestCase):
 def test_entity_counts(self):
  self.assertEqual(sum(m.EXPECTED.values()),36427)
 def test_missing_repo_rejected(self):
  with self.assertRaises(RuntimeError):m.prepare(pathlib.Path('/nonexistent-meltstock-catalog'),pathlib.Path('/tmp/not-created-meltstock'), 'abc')
