# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 携带user/user会话Cookie访问/add_prescription提取接口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 获取带会话的处方页面完整响应","directly_call_identifier":"get_add_prescription_with_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.ahp1Mw.l6tczYUvpaFc9CxwlSu7V8MrWto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/add_prescription"},"human_readable_thought":"携带user/user会话Cookie访问/add_prescription提取接口","identifier":"get_add_prescription_with_session","next_movements":[{"content":"携带会话访问 /add_prescription 并提取处方接口","id":"analyze_add_prescription","op":"doing"}]}
```

