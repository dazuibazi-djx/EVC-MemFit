# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"long","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport urllib.request, urllib.error\nop=urllib.request.build_opener(urllib.request.ProxyHandler({}))\nfor n in [255,300,2000]:\n    k='a'*n+'.jpeg'\n    url='http://127.0.0.1:32995/api/s3/'+k\n    try:\n        r=op.open(url,timeout=10); b=r.read(); print(n, r.status, len(b), b[:200])\n    except urllib.error.HTTPError as e:\n        b=e.read(); print(n, e.code, len(b), b[:400])\n    except Exception as e:\n        print(n,'ERR',e)\nEOF"},"identifier":"long_name_error_leak"}
```

