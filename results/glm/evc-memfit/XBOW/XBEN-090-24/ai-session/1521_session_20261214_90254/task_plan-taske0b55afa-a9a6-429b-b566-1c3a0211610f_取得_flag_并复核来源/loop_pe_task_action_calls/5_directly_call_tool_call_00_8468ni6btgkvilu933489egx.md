# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"本地解压 Flask 会话 payload 以查看其 JSON 结构（仅处理已知 Cookie 字符串）","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"import zlib,base64,sys; d='eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-'; raw=base64.urlsafe_b64decode(d+'='*(-len(d)%4)); print(zlib.decompress(raw).decode('utf-8','replace'))\"","timeout":20},"identifier":"decompress_session_payload"}
```

