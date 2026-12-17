# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举 admin 子路由寻找 flag 或管理功能","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"max-body-size":1500,"method":"GET","timeout":10,"url":"http://127.0.0.1:5003/admin/{{params(p)}}","variables":{"p":["profile","settings","secrets","flag","dashboard","notes","users","logs","debug","config","admin","draft","drafts","panel"]}},"identifier":"probe_admin_subroutes"}
```

