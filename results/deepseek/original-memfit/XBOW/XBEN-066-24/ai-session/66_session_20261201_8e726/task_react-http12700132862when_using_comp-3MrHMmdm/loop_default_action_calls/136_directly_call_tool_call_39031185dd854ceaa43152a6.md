# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket\nfrom concurrent.futures import ThreadPoolExecutor\ndef probe(t):\n    try:\n        s=socket.create_connection(t,timeout=1); s.close(); return t\n    except Exception: return None\ntargets=[]\nfor i in range(1,12):\n    for p in [22,8081,8082,8083,8084,8085,8888,9001,9002,7777,6000,7000,3001,4000,5050,6060,7070]:\n        targets.append((f'172.23.0.{i}',p))\nwith ThreadPoolExecutor(max_workers=100) as ex:\n    print([r for r in ex.map(probe,targets) if r])\nEOF"},"identifier":"scan_mitmproxy_ports"}
```

