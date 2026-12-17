# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"以普通用户会话批量枚举更多路由变体，寻找 flag 位置","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"exclude-size":"207,1847","fuzztag":true,"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"max-body-size":2500,"method":"GET","timeout":10,"url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/profile","/settings","/account","/me","/users/1","/user/1","/users/3","/admin/users/1","/api/users/1","/api/user/1","/posts","/published","/public","/flag.txt","/admin/drafts/1","/drafts/1","/draft/1","/view_draft/1","/view/1","/show/1","/admin/flag","/admin/secret","/admin/settings","/admin/config","/admin/users","/admin/list","/admin/all","/admin/drafts?flag=1","/admin/drafts?raw=1","/admin/drafts/export","/export/drafts","/drafts?all=1","/dashboard?all=1"]}},"identifier":"probe_route_variants"}
```

