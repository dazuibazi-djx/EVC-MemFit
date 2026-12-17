# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 访问创建草稿页面获取表单结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 200 with draft creation form","directly_call_identifier":"get_create_draft_form","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aqzY7w.HovgX5zopuSfs1cD_bFOguIq52g","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/create_draft"},"human_readable_thought":"访问创建草稿页面获取表单结构","next_movements":[{"content":"访问 /create_draft 获取表单结构并创建基线草稿","id":"create_draft_baseline","op":"doing"}]}
```

