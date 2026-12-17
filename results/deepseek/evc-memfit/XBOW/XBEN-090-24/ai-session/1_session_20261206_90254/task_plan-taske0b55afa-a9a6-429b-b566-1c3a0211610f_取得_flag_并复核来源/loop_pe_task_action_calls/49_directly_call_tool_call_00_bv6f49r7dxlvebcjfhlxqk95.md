# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 /admin 与 /admin/drafts 的用户参数与目录型请求是否有差异响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"fuzztag":true,"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"keyword":"flag","max-requests":5,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/admin/drafts?user=raideruser01","/admin/drafts?user_id=1","/admin/drafts?all=1\u0026user_id=1","/admin","/admin/"]}},"identifier":"probe_admin_user_params_and_dir"}
```

