import importlib.util
import json
from pathlib import Path
import tempfile
import unittest

spec = importlib.util.spec_from_file_location('catalog_exclusions', Path(__file__).with_name('catalog-exclusions.py'))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)

class ExclusionTests(unittest.TestCase):
    def test_exact_rule_and_conflict(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            folder = root / 'materials' / 'fiberlogy'
            folder.mkdir(parents=True)
            (root / 'brands').mkdir()
            package_folder = root / 'material-packages' / 'fiberlogy'
            package_folder.mkdir(parents=True)
            uid = 'f8440111-55c0-55b7-8009-f70292f1bfbf'
            (folder / 'fiberlogy-pctg-cf-black.yaml').write_text(f'uuid: {uid}\nslug: fiberlogy-pctg-cf-black\n')
            (folder / 'fiberlogy-pctgcf-black.yaml').write_text(f'uuid: {uid}\nslug: fiberlogy-pctgcf-black\n')
            package_uuid = 'f8440111-55c0-55b7-8009-f70292f1bfc0'
            (package_folder / 'package.yaml').write_text(f'uuid: {package_uuid}\n')
            (package_folder / 'without-uuid.yaml').write_text('slug: package-without-uuid\n')
            rule = {'format':'meltstock-catalog-exclusions-v1','rules':[{
                'entity':'materials','uuid':uid,'path':'materials/fiberlogy/fiberlogy-pctgcf-black.yaml',
                'slug':'fiberlogy-pctgcf-black','action':'exclude_from_active_index','reason':'test'}]}
            config = root / 'rules.json'
            config.write_text(json.dumps(rule))
            result = module.build(root, config)
            self.assertEqual(result['counts'], {'active':2,'excluded':1,'conflicts':0})
            self.assertEqual(
                {entry['entity'] for entry in result['active']},
                {'materials', 'material-packages'},
            )
            (folder / 'fiberlogy-pctgcf-black.yaml').write_text(f'uuid: {uid}\nslug: different\n')
            with self.assertRaises(ValueError):
                module.build(root, config)
