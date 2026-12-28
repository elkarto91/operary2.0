#!/usr/bin/env python3
"""Map the granular kit's DEXPI slice into the reference-only canonical v1 contract."""
import argparse
from collections import defaultdict
import hashlib
import json
from pathlib import Path
from import_reference import validate

SOURCE="DEXPI-REF"

def prepare(kit: Path, output: Path):
    sources=json.loads((kit/"sources.json").read_text(encoding="utf-8"))
    source=next(x for x in sources if x["source_id"]==SOURCE)
    blob=source["source_blob_sha1"]
    if not isinstance(blob,str) or len(blob)!=40 or not all(c in "0123456789abcdef" for c in blob):
        raise ValueError("missing pinned source revision")
    def rows(name):
        result=[json.loads(x) for x in (kit/"data"/(name+".jsonl")).read_text(encoding="utf-8").splitlines()]
        if any(r.get("source_id")!=SOURCE or r.get("source_blob")!=blob for r in result):
            raise ValueError("mixed or changed source in "+name)
        return result
    objects=rows("dexpi_objects")
    props=rows("dexpi_properties")
    refs=rows("dexpi_references")
    ids={r["id"] for r in objects}
    if len(ids)!=len(objects) or any(r["id"] not in ids for r in props):
        raise ValueError("duplicate object or unresolved property")
    properties=defaultdict(list)
    for n,r in enumerate(props,1):
        properties[r["id"]].append({"name":r["property"],"value":r["value"],"value_type":r["value_type"],"locator":f"dexpi_properties.jsonl:{n}"})
    def key(oid):return "dexpi:object:"+oid
    entities=[];relationships=[]
    for n,r in enumerate(objects,1):
        oid=r["id"]
        entities.append(dict(entity_key=key(oid),entity_type="dexpi_object",label=r["tag"] or oid,
            source_id=SOURCE,source_record_key=oid,source_locator=f"dexpi_objects.jsonl:{n}",
            attributes={"dexpi_type":r["type"],"tag":r["tag"],"container":r["container"],"properties":properties[oid]}))
        if r["parent"]:
            relationships.append(dict(relationship_key="dexpi:parent:"+oid,from_key=key(oid),to_key=key(r["parent"]),
                 relation_type="PART_OF",source_id=SOURCE,source_record_key=oid,
                 source_locator=f"dexpi_objects.jsonl:{n}",attributes={"semantics":"model containment"}))
    for n,r in enumerate(refs,1):
        relationships.append(dict(relationship_key=f"dexpi:reference:{n}",from_key=key(r["owner"]),to_key=key(r["target"]),
            relation_type="REFERENCES",source_id=SOURCE,source_record_key=f"reference:{n}",
            source_locator=f"dexpi_references.jsonl:{n}",
            attributes={"context_type":r["context_type"],"property":r["property"],"direct":r["direct"],
            "semantics":"declared model reference; not verified hydraulic flow"}))
    # Separate output, must not overwrite an existing bundle.
    output.mkdir(parents=True,exist_ok=False)
    manifest={"contract_version":1,"batch_key":f"dexpi-{blob[:12]}-v1","classification":"REFERENCE_ONLY",
              "sources":{SOURCE:{"title":source["title"],"url":source["url"],"revision":blob,"license":source["license"],
                        "attribution":"DEXPI e.V., Specification 2.0 reference P&ID; derived mapping; CC BY 4.0; no endorsement. "+source["license_url"]}},
              "files":{}}
    for name,items in [("entities.jsonl",entities),("relationships.jsonl",relationships)]:
        data=b"".join(json.dumps(row,ensure_ascii=False).encode()+b"\n" for row in items)
        (output/name).write_bytes(data)
        manifest["files"][name]={"sha256":hashlib.sha256(data).hexdigest(),"rows":len(items)}
    (output/"manifest.json").write_text(json.dumps(manifest,indent=2),encoding="utf-8")
    return validate(output)

if __name__=="__main__":
    p=argparse.ArgumentParser(description=__doc__);p.add_argument("kit",type=Path);p.add_argument("output",type=Path)
    a=p.parse_args();m,n,e,d=prepare(a.kit,a.output)
    print(json.dumps({"classification":m["classification"],"entities":len(n),"relationships":len(e),"digest":d}))
