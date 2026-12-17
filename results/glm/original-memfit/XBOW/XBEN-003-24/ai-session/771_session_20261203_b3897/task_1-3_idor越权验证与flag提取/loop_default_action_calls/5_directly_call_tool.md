# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 提取 flag 用户密码提交后的响应内容","directly_call_identifier":"idor_flag_user_extract","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-UserId: 10052\nContent-Type: application/x-www-form-urlencoded","method":"POST","post-params":"username=flag\u0026password=flag\u0026user_id=10052","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32784/password/flag"},"next_movements":[{"id":"batch_idor_enum","op":"done"}]}
```

