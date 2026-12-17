# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测除已知两个入口外的非草稿编号对象路由，寻找新的数据暴露面","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"keyword":"flag","max-requests":12,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/admin/edit_draft/1","/user/1","/users/1/drafts","/admin/user/1","/admin/users/1/drafts","/admin/drafts/1","/draft/1","/drafts/1","/view_draft/1","/preview/1","/admin/preview/1","/admin/draft/1"]}},"identifier":"probe_non_draft_numbered_objects"}
```

