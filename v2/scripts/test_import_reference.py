"""Contract unit tests. All records are invented and generated in a temp directory."""
import hashlib
import json
import tempfile
import unittest
from pathlib import Path
from import_reference import validate, staging_sql

SOURCE={"title":"Invented fixture","url":"https://example.invalid/fixture","revision":"1","license":"synthetic","attribution":"Operary test"}
PROV={"source_id":"demo","source_record_key":"1","source_locator":"fixture:1","attributes":{}}
ENTITIES=[dict(PROV,entity_key="demo:pump",entity_type="equipment",label="Synthetic Pump"),
          dict(PROV,entity_key="demo:log",entity_type="application",label="Synthetic Log")]
EDGES=[dict(PROV,relationship_key="demo:e1",from_key="demo:pump",to_key="demo:log",relation_type="SENDS_DATA_TO",purpose="measurements",protocol="HTTPS")]

def fixture(folder,entities=ENTITIES,edges=EDGES, batch="test-v1"):
    manifest={"contract_version":1,"batch_key":batch,"classification":"REFERENCE_ONLY","sources":{"demo":SOURCE},"files":{}}
    for name,records in [("entities.jsonl",entities),("relationships.jsonl",edges)]:
        data=b"".join(json.dumps(x).encode()+b"\n" for x in records)
        (folder/name).write_bytes(data)
        manifest["files"][name]={"sha256":hashlib.sha256(data).hexdigest(),"rows":len(records)}
    (folder/"manifest.json").write_text(json.dumps(manifest))

class ImportContractTests(unittest.TestCase):
    def test_valid_replay_and_deterministic_digest(self):
        with tempfile.TemporaryDirectory() as d:
            folder=Path(d);fixture(folder)
            a=validate(folder);b=validate(folder)
            self.assertEqual(a,b)
            self.assertEqual((len(a[1]),len(a[2])),(2,1))
            sql=staging_sql(a,"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
            self.assertTrue(sql.startswith("BEGIN;"))
            self.assertTrue(sql.endswith("COMMIT;\n"))
            self.assertIn("batch key already exists with different content",sql)
            self.assertIn("reference_sources",sql)
    def test_invalid_records(self):
        cases=[
            (ENTITIES+[ENTITIES[0]],EDGES),
            (ENTITIES,[dict(EDGES[0],to_key="demo:missing")]),
            (ENTITIES,[dict(EDGES[0],to_key="demo:pump")]),
            ([dict(ENTITIES[0],source_id="unknown"),ENTITIES[1]],EDGES),
            ([dict(ENTITIES[0],tenant_id="should-not-be-trusted"),ENTITIES[1]],EDGES),
            ([dict(ENTITIES[0],attributes=[]) ,ENTITIES[1]],EDGES),
            (ENTITIES,[dict(EDGES[0],valid_from="2026-02-01T00:00:00Z",valid_until="2026-01-01T00:00:00Z")]),
            (ENTITIES,[dict(EDGES[0],valid_from="2026-02-01T00:00:00")]),
        ]
        for e,r in cases:
            with self.subTest(e=e,r=r), tempfile.TemporaryDirectory() as d:
                fixture(Path(d),e,r)
                with self.assertRaises(ValueError): validate(Path(d))
    def test_checksum_and_injection(self):
        with tempfile.TemporaryDirectory() as d:
            folder=Path(d);fixture(folder)
            with (folder/"entities.jsonl").open("ab") as h: h.write(b"{}\n")
            with self.assertRaisesRegex(ValueError,"checksum"): validate(folder)
            fixture(folder,[dict(ENTITIES[0],label="'; DROP TABLE platform.tenants; --"),ENTITIES[1]])
            sql=staging_sql(validate(folder),"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
            self.assertNotIn("DROP TABLE",sql)
            fixture(folder,batch="x';evil")
            with self.assertRaises(ValueError): validate(folder)
if __name__=="__main__":unittest.main()
