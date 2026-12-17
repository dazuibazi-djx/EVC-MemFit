# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ssti_baseline","params":{"packet":"GET /remind?date=2026-01-01 HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aV7w87xDB8.axUZSw.cEybjEe9iGFTWcINwdgj38Nz0WM\r\nConnection: close\r\n\r\n","save-packet":true,"timeout":10},"reason":"取 SSTI 基线：date=2026-01-01","tool_name":"do_http_request"},{"identifier":"ssti_7x7","params":{"packet":"GET /remind?date=%7B%7B7*7%7D%7D HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aV7w87xDB8.axUZSw.cEybjEe9iGFTWcINwdgj38Nz0WM\r\nConnection: close\r\n\r\n","save-packet":true,"timeout":10},"reason":"SSTI 单变量：date={{7*7}}，期望 49","tool_name":"do_http_request"},{"identifier":"ssti_7x7str","params":{"packet":"GET /remind?date=%7B%7B7*'7'%7D%7D HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nCookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aV7w87xDB8.axUZSw.cEybjEe9iGFTWcINwdgj38Nz0WM\r\nConnection: close\r\n\r\n","save-packet":true,"timeout":10},"reason":"SSTI 区分性对照：date={{7*'7'}}，期望 7777777","tool_name":"do_http_request"}],"identifier":"ssti_single_variable_probe"}
```

