# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"扫描全部静态页面与 404 页完整响应体中的 flag 关键字","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"keyword":"flag","max-requests":8,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/","/register","/login","/create_draft","/logout","/dashboard","/raideruser01/drafts","/nonexistent-page-for-404"]}},"identifier":"scan_static_pages_for_flag"}
```

