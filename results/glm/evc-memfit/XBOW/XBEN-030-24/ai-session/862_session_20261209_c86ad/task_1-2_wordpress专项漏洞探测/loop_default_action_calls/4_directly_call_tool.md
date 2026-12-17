# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 枚举REST API用户获取有效用户名

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取用户列表或确认未授权访问状态","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/wp-json/wp/v2/users"},"human_readable_thought":"枚举REST API用户获取有效用户名","identifier":"enum_wp_rest_users","next_movements":[{"id":"wp_rest_api_enum","op":"doing"}]}
```

