# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 302 redirect to draft detail or 200 with draft ID","directly_call_identifier":"create_baseline_draft","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.aqzY7w.HovgX5zopuSfs1cD_bFOguIq52g","method":"POST","post-params":"title=baseline_test\u0026content=hello+world\u0026submit=Save+Draft","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/create_draft"},"next_movements":[{"content":"POST /create_draft 创建基线草稿记录ID与URL","id":"create_draft_baseline","op":"doing"}]}
```

