# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测 flag 可能所在的其他路由与参数变体","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"fuzztag":true,"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"max-body-size":1200,"method":"GET","timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/users/1/drafts","/user/1/drafts","/u/1","/users","/admin/users","/admin/flag","/flag","/admin_draft","/draft/1","/view_draft/1","/drafts/1","/admin/drafts/1","/admin/draft/1","/edit_draft/1/content","/raw_draft/1","/api/edit_draft/1","/edit_draft/1.json","/edit_draft/0","/edit_draft/-1","/edit_draft/1?raw=1"]}},"identifier":"probe_flag_candidate_routes"}
```

