# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量尝试常见用户名登录获取不同user_id的合法session","directly_call_identifier":"enum_usernames_login","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32844","body":"username={{PATH}}\u0026password={{PATH}}","concurrent":6,"keyword":"user_id","method":"POST","paths":"/password/admin\n/password/root\n/password/user\n/password/user1\n/password/guest\n/password/test","redirect-times":0,"timeout":10},"next_movements":[{"id":"enum_other_usernames","op":"doing"}]}
```

