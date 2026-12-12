import importlib
from pathlib import Path
import sys
import unittest


GENERATED = Path(__file__).resolve().parent / "gen"


class GeneratedBindingsTest(unittest.TestCase):
    def test_imports_and_nats_options(self):
        sys.path.insert(0, str(GENERATED))
        self.addCleanup(sys.path.remove, str(GENERATED))

        for path in sorted(GENERATED.rglob("*_pb2.py")):
            module = ".".join(path.relative_to(GENERATED).with_suffix("").parts)
            with self.subTest(module=module):
                importlib.import_module(module)

        from example.v1 import service_pb2
        from natsmicro import options_pb2

        self.assertEqual(options_pb2.DESCRIPTOR.name, "natsmicro/options.proto")
        service = service_pb2.DESCRIPTOR.services_by_name["ExampleService"]
        method = service.methods_by_name["AdminReset"]
        self.assertTrue(method.GetOptions().Extensions[options_pb2.endpoint].skip)
