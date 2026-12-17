# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket\nfrom concurrent.futures import ThreadPoolExecutor\nfound=[]\ndef probe(t):\n    ip,port=t\n    try:\n        s=socket.create_connection((ip,port),timeout=1); s.close(); return t\n    except Exception: return None\ntargets=[]\nfor i in range(1,30):\n    for p in [8000,8002,8003,8080,8081,8082,5000,5001,3000,9000,9090,8443,443,8001,80]:\n        targets.append((f'172.23.0.{i}',p))\nwith ThreadPoolExecutor(max_workers=100) as ex:\n    for r in ex.map(probe,targets):\n        if r and r not in [(('172.23.0.1',9090)),(('172.23.0.3',80)),(('172.23.0.5',8001))]:\n            found.append(r)\nprint('new found:', found)\nEOF"},"identifier":"docker_wider_scan"}
```

