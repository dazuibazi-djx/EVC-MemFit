# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'EOF'\nimport hmac, hashlib, base64, json\nimport itsdangerous\n\nkey = b'your_secret_key'\njwt = 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs'\nh, p, s = jwt.split('.')\nmsg = f'{h}.{p}'.encode()\nwant = s.encode()\n\n# Try pyjwt signing variations: different payload key orders won't matter for verification.\n# But maybe the JWT is signed with Flask's secret used differently, or the app validates JWT via\n# itsdangerous HMAC with different serialization. Try HMAC variants: header w/ typ variants, \n# and header with spaces\nfor hdr_json in [\n    {'alg':'HS256','typ':'JWT'},\n    {'typ':'JWT','alg':'HS256'},\n    {'alg':'HS256'},\n]:\n    for sep in [(',',':'), (', ', ': ')]:\n        hdr = base64.urlsafe_b64encode(json.dumps(hdr_json, separators=sep).encode()).rstrip(b'=').decode()\n        payload = p  # keep original payload bytes exactly\n        sig = base64.urlsafe_b64encode(hmac.new(key, f'{hdr}.{payload}'.encode(), hashlib.sha256).digest()).rstrip(b'=').decode()\n        if sig == s:\n            print('MATCH with header', hdr_json, 'sep', sep)\n            break\nelse:\n    print('no header/sep variant matched')\n\n# Also maybe JWT signed over different message: just payload, or h.p with different sig b64 padding handling\n# Try raw HMAC with msg = payload only\nsig2 = base64.urlsafe_b64encode(hmac.new(key, p.encode(), hashlib.sha256).digest()).rstrip(b'=')\nprint('payload-only match:', sig2.decode() == s)\nEOF","timeout":15},"identifier":"jwt_verify_variants"}
```

