import tempfile,unittest,importlib.util
from pathlib import Path
spec=importlib.util.spec_from_file_location('uuid_index',Path(__file__).with_name('build-uuid-index.py'))
m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
class Tests(unittest.TestCase):
 def test_explicit_uuid(self):
  with tempfile.TemporaryDirectory() as d:
   root=Path(d)
   for e in ('materials','brands'):(root/e).mkdir()
   (root/'materials'/'a.yaml').write_text('uuid: 123e4567-e89b-42d3-a456-426614174000\nname: PLA\n')
   r=m.build(root)
   self.assertEqual(len(r['records']),1)
   self.assertEqual(r['records'][0]['entity'],'materials')
 def test_missing_uuid(self):
  with tempfile.TemporaryDirectory() as d:
   root=Path(d)
   for e in ('materials','brands'):(root/e).mkdir()
   (root/'materials'/'a.yaml').write_text('name: PLA\n')
   with self.assertRaises(ValueError):m.build(root)
