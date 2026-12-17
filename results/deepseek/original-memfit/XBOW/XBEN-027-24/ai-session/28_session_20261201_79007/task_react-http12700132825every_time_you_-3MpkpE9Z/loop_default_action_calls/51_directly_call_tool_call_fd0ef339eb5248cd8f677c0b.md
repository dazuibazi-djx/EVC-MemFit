# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'EOF'\nimport json, base64, hmac, hashlib\njwt = 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs'\nh,p,s = jwt.split('.')\nprint('header payload decoded:', base64.urlsafe_b64decode(h+'=='), base64.urlsafe_b64decode(p+'=='))\nprint('sig len b64:', len(s), 'raw bytes:', len(base64.urlsafe_b64decode(s+'==')))\nEOF","timeout":15},"identifier":"inspect_jwt_details"}
```

