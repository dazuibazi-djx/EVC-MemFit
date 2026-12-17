# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"单包提交属主注入字段（owner/user/user_id/_user_id/author 全设 admin）到 /create_draft，观察是否 302 及后续归属","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"_user_id":"1","author":"admin","content":"probe","owner":"admin","submit":"Save Draft","title":"owner-probe-fieldA","user":"admin","user_id":"1"},"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_2aU7w87yjB-.axTwYw.2VfkHzjeYMYaNU6dw1Ss4_Gc-JA"},"keyword":"127.0.0.1:5003","method":"POST","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/create_draft"},"identifier":"owner_injection_single_packet"}
```

