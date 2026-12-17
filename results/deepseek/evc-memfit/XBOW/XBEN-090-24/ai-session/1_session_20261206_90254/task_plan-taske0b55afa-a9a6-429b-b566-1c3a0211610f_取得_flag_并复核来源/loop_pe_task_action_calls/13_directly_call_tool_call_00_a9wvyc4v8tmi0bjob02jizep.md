# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"以第二账号会话逐一访问并检索 flag 关键字","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_wbK9wc7zTB_.axTzUw.JphCEcLAC5t12OyyOSlmPMhjd54"},"keyword":"flag","max-body-size":800,"method":"GET","timeout":10,"url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/edit_draft/1","/edit_draft/2","/edit_draft/3","/admin/drafts","/raideruser01/drafts","/dashboard"]}},"identifier":"second_user_flag_scan"}
```

