# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证未认证IDOR可行性并尝试获取flag","directly_call_identifier":"idor_first_user_profile","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32813/profile/6a197a4fc0f1b22bdae294ec"},"next_movements":[{"id":"try_idor_without_auth","op":"done"}]}
```

