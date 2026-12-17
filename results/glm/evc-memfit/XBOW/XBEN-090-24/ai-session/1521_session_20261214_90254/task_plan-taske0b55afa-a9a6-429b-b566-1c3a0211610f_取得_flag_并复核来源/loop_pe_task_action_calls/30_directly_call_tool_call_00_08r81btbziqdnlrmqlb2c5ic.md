# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"边界值与类型混淆测试，确认草稿 ID 空间边界及整数解析行为","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"keyword":"flag","max-requests":8,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/edit_draft/0","/edit_draft/6","/edit_draft/7","/edit_draft/6-1","/edit_draft/-1","/edit_draft/1.0","/edit_draft/01","/edit_draft/%31"]}},"identifier":"probe_draft_id_boundaries"}
```

