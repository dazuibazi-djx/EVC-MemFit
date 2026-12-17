# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket\nfrom concurrent.futures import ThreadPoolExecutor\ndef probe(t):\n    try:\n        s=socket.create_connection(t,timeout=1); s.close(); return t\n    except Exception: return None\ntargets=[]\nfor i in range(1,12):\n    for p in range(7995,8010):\n        targets.append((f'172.23.0.{i}',p))\n    for p in [5000,5001,8080,9000,80]:\n        targets.append((f'172.23.0.{i}',p))\nwith ThreadPoolExecutor(max_workers=120) as ex:\n    print(sorted(r for r in ex.map(probe,targets) if r))\nEOF"},"identifier":"scan_chipset_port"}
```

