# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"核实新建草稿的 ID 归属，并检查 admin 列表是否混入新草稿","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"keyword":"raideruser01 probe four","max-requests":4,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/raideruser01/drafts","/admin/drafts","/edit_draft/4","/edit_draft/5"]}},"identifier":"verify_new_draft_owner_and_admin_list"}
```

