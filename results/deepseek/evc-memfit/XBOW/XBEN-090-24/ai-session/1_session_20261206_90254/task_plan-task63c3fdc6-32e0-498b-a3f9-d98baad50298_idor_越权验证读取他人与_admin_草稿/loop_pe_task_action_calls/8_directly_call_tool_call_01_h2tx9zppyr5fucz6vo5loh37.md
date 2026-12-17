# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举管理/敏感顶层路由与参数变体","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"max-body-size":1500,"method":"GET","timeout":10,"url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/admin/drafts?user=admin","/admin/drafts?user_id=1","/admin/drafts?all=true","/dashboard?user=admin","/notes","/secret","/secrets","/config","/settings","/internal","/backup","/admin/export","/export","/admin/logs"]}},"identifier":"probe_sensitive_toplevel"}
```

