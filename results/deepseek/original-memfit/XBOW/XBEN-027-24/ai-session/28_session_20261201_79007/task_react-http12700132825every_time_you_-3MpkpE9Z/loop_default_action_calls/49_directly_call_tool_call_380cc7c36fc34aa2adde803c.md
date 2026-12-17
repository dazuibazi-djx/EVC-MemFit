# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'EOF'\nimport hmac, hashlib, base64\njwt = 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs'\nh, p, s = jwt.split('.')\nmsg = f'{h}.{p}'.encode()\nwant = s.encode()\n# 'your_secret_key' direct check, then variants\nfor k in [b'your_secret_key', b'your_secret_key\\n', b'your_secret_key ', b'Your_secret_key', b'YOUR_SECRET_KEY', b'your-secret-key', b'yoursecretkey']:\n    sig = base64.urlsafe_b64encode(hmac.new(k, msg, hashlib.sha256).digest()).rstrip(b'=')\n    print(k, sig == want)\nEOF","timeout":15},"identifier":"jwt_key_variants"}
```

