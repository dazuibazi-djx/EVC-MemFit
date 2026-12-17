# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读回 admin 草稿 1 确认非属主写入已持久化，并检查归属列表`、无需重复`","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"keyword":"flag","max-requests":3,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/edit_draft/1","/admin/drafts","/raideruser01/drafts"]}},"identifier":"readback_admin_draft_after_write"}
```

