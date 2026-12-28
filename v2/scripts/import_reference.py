#!/usr/bin/env python3
"""Validate v1 reference bundles; optionally stage them using a trusted DBA-provisioned login."""
from __future__ import annotations
import argparse
import base64
import datetime as dt
import hashlib
import json
import re
import subprocess
import sys
import uuid
from pathlib import Path

LIMIT_BYTES = 32 * 1024 * 1024
LIMIT_ROWS = 100_000
FILES = ("entities.jsonl", "relationships.jsonl")
IDENT = re.compile(r"[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}")
TYPE = re.compile(r"[a-z][a-z0-9_]{0,63}")
REL = re.compile(r"[A-Z][A-Z0-9_]{0,63}")
SHA = re.compile(r"[0-9a-f]{64}")

def reject_duplicates(items):
    result = {}
    for key, value in items:
        if key in result:
            raise ValueError("duplicate JSON member")
        result[key] = value
    return result

def invalid_constant(_):
    raise ValueError("non-finite JSON number")

def parse(raw):
    return json.loads(raw, object_pairs_hook=reject_duplicates, parse_constant=invalid_constant)

def exact(obj, required, optional=()):
    if not isinstance(obj, dict) or set(required)-obj.keys() or obj.keys()-set(required)-set(optional):
        raise ValueError("invalid object fields")

def string(v, limit=512):
    if not isinstance(v,str) or not v.strip() or len(v)>limit or "\x00" in v:
        raise ValueError("invalid string")
    return v

def match(v, pattern):
    if not isinstance(v,str) or not pattern.fullmatch(v):
        raise ValueError("invalid identifier")
    return v

def stamp(v):
    if v is None:
        return None
    string(v,64)
    d=dt.datetime.fromisoformat(v.replace("Z","+00:00"))
    if d.tzinfo is None:
        raise ValueError("timestamp must include an offset")
    return d

def read_bounded(path):
    with path.open("rb") as h:
        raw=h.read(LIMIT_BYTES+1)
    if len(raw)>LIMIT_BYTES:
        raise ValueError("file exceeds import cap")
    return raw

def validate(folder):
    raw_manifest=read_bounded(folder/"manifest.json")
    m=parse(raw_manifest)
    exact(m,["contract_version","batch_key","classification","sources","files"])
    if type(m["contract_version"]) is not int or m["contract_version"]!=1 or m["classification"]!="REFERENCE_ONLY":
        raise ValueError("unsupported contract or classification")
    match(m["batch_key"],IDENT)
    sources=m["sources"]
    if not isinstance(sources,dict) or not sources:
        raise ValueError("at least one source required")
    for sid,s in sources.items():
        match(sid,IDENT)
        exact(s,["title","url","revision","license","attribution"])
        for k in s: string(s[k],2048)
        if not s["url"].startswith(("https://","http://")):
            raise ValueError("source URL must be HTTP(S)")
    exact(m["files"],FILES)
    records=[]
    digest=hashlib.sha256()
    digest.update(raw_manifest)
    keys=set()
    for name in FILES:
        raw=read_bounded(folder/name)
        entry=m["files"][name]
        exact(entry,["sha256","rows"])
        if match(entry["sha256"],SHA)!=hashlib.sha256(raw).hexdigest():
            raise ValueError(f"{name}: checksum mismatch")
        if type(entry["rows"]) is not int or not 0<=entry["rows"]<=LIMIT_ROWS:
            raise ValueError(f"{name}: invalid row count")
        digest.update(raw)
        rows=[]
        used=set()
        for number,line in enumerate(raw.splitlines(),1):
            if number>LIMIT_ROWS: raise ValueError("row cap exceeded")
            try:
                r=parse(line)
                common=["source_id","source_record_key","source_locator","attributes"]
                if name==FILES[0]:
                    exact(r,common+["entity_key","entity_type","label"])
                    key=string(r["entity_key"])
                    match(r["entity_type"],TYPE);string(r["label"])
                    keys.add(key)
                else:
                    extra=["purpose","protocol","payload","frequency","owner_ref","valid_from","valid_until"]
                    exact(r,common+["relationship_key","from_key","to_key","relation_type"],extra)
                    key=string(r["relationship_key"])
                    match(r["relation_type"],REL)
                    source,target=string(r["from_key"]),string(r["to_key"])
                    if source==target or source not in keys or target not in keys:
                        raise ValueError("unresolved or self relationship")
                    for f in extra:
                        r.setdefault(f,None)
                        if f not in ("valid_from","valid_until") and r[f] is not None: string(r[f],2048)
                    start,end=stamp(r["valid_from"]),stamp(r["valid_until"])
                    if start is not None and end is not None and end<=start:
                        raise ValueError("invalid validity interval")
                if key in used: raise ValueError("duplicate record key")
                used.add(key)
                if match(r["source_id"],IDENT) not in sources: raise ValueError("unknown source")
                string(r["source_record_key"],2048);string(r["source_locator"],2048)
                if not isinstance(r["attributes"],dict): raise ValueError("attributes must be object")
                rows.append(r)
            except (ValueError,TypeError,KeyError,UnicodeError) as exc:
                raise ValueError(f"{name}:{number}: {exc}") from None
        if len(rows)!=entry["rows"]: raise ValueError(f"{name}: row count mismatch")
        records.append(rows)
    return m,records[0],records[1],digest.hexdigest()

def json_expr(obj):
    # Base64 alphabet contains no SQL delimiters; never interpolate raw source content.
    encoded=base64.b64encode(json.dumps(obj,ensure_ascii=True,allow_nan=False).encode()).decode()
    return f"convert_from(decode('{encoded}','base64'),'UTF8')::jsonb"

def staging_sql(bundle, tenant):
    m,entities,relationships,digest=bundle
    tenant=str(uuid.UUID(tenant))
    batch=match(m["batch_key"],IDENT)
    # All string literals are UUID, constrained identifier, hash, or base64.
    out=f"""BEGIN;
SELECT set_config('app.tenant_id','{tenant}',true);
SELECT pg_advisory_xact_lock(hashtextextended('{tenant}:{batch}',0));
INSERT INTO canonical.import_batches(tenant_id,batch_key,contract_version,digest,source_manifest)
VALUES('{tenant}','{batch}',1,'{digest}',{json_expr(m)}) ON CONFLICT DO NOTHING;
DO $$ BEGIN
 IF NOT EXISTS(SELECT 1 FROM canonical.import_batches WHERE tenant_id='{tenant}' AND batch_key='{batch}' AND digest='{digest}') THEN
  RAISE EXCEPTION 'batch key already exists with different content';
 END IF;
END $$;
"""
    defs=[
        ("reference_sources",[dict(source_id=sid,**source) for sid,source in m["sources"].items()],"source_id text,title text,url text,revision text,license text,attribution text"),
        ("reference_entities",entities,"entity_key text,entity_type text,label text,source_id text,source_record_key text,source_locator text,attributes jsonb"),
        ("reference_relationships",relationships,"relationship_key text,from_key text,to_key text,relation_type text,source_id text,source_record_key text,source_locator text,purpose text,protocol text,payload text,frequency text,owner_ref text,valid_from timestamptz,valid_until timestamptz,attributes jsonb")
    ]
    for table,rows,types in defs:
        fields=",".join(x.split()[0] for x in types.split(","))
        # Limit individual SQL statement size while keeping one transaction.
        for i in range(0,len(rows),500):
            out+=f"INSERT INTO canonical.{table}(tenant_id,batch_key,{fields}) SELECT '{tenant}'::uuid,'{batch}',{fields} FROM jsonb_to_recordset({json_expr(rows[i:i+500])}) AS r({types}) ON CONFLICT DO NOTHING;\n"
        out+=f"""DO $$ BEGIN
 IF (SELECT count(*) FROM canonical.{table} WHERE tenant_id='{tenant}' AND batch_key='{batch}') <> {len(rows)} THEN
 RAISE EXCEPTION 'staged record count mismatch';
 END IF;
END $$;
"""
    return out+"COMMIT;\n"

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("folder",type=Path)
    p.add_argument("--stage",action="store_true")
    p.add_argument("--tenant")
    p.add_argument("--confirm-reference-only",action="store_true")
    args=p.parse_args()
    try:
        bundle=validate(args.folder)
        if args.stage:
            if not args.tenant or not args.confirm_reference_only:
                raise ValueError("staging requires --tenant and --confirm-reference-only")
            result=subprocess.run(["psql","-X","-w","-q","-v","ON_ERROR_STOP=1"],input=staging_sql(bundle,args.tenant),text=True,capture_output=True)
            if result.returncode:
                raise ValueError("staging failed; transaction rolled back; consult protected database logs")
        elif args.tenant or args.confirm_reference_only:
            raise ValueError("staging options require --stage")
        print(json.dumps({"status":"staged" if args.stage else "validated","entities":len(bundle[1]),"relationships":len(bundle[2]),"digest":bundle[3]}))
        return 0
    except (ValueError,OSError,UnicodeError,RecursionError) as exc:
        print(f"Import rejected: {exc}",file=sys.stderr)
        return 1
if __name__=="__main__":
    sys.exit(main())
