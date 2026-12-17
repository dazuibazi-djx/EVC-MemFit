# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"回滚：提交单个空格字符使原为空的 content 恢复为空字符串语义外的原始状态","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"title=admin_draft\u0026content=+\u0026submit=Save+Draft","headers":{"Content-Type":"application/x-www-form-urlencoded","Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/edit_draft/1"},"identifier":"rollback_admin_draft_content"}
```

