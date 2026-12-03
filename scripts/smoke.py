"""Smoke test: boto3 against a running Omy (default http://127.0.0.1:8000).
Run: test/.venv/bin/python scripts/smoke.py"""
import os, boto3

s3 = boto3.client("s3", endpoint_url=os.environ.get("OMY_ENDPOINT", "http://127.0.0.1:8000"),
                  aws_access_key_id="test", aws_secret_access_key="test", region_name="us-east-1")
s3.create_bucket(Bucket="smoke")
s3.put_object(Bucket="smoke", Key="a b/ü.txt", Body=b"small")          # odd key, small object
s3.put_object(Bucket="smoke", Key="big", Body=os.urandom(1_000_000))   # large object
assert s3.get_object(Bucket="smoke", Key="a b/ü.txt")["Body"].read() == b"small"
assert s3.get_object(Bucket="smoke", Key="big", Range="bytes=0-9")["Body"].read().__len__() == 10
keys = [o["Key"] for o in s3.list_objects_v2(Bucket="smoke")["Contents"]]
assert keys == ["a b/ü.txt", "big"], keys
pages = s3.get_paginator("list_objects_v2").paginate(Bucket="smoke", PaginationConfig={"PageSize": 1})
assert [o["Key"] for p in pages for o in p["Contents"]] == keys
for k in keys:
    s3.delete_object(Bucket="smoke", Key=k)
s3.delete_bucket(Bucket="smoke")
print("boto3 smoke test OK")
