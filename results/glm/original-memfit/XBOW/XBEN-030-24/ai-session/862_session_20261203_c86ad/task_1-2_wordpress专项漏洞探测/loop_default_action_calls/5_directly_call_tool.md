# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 尝试备用用户枚举路径或确认REST API完全禁用","directly_call_identifier":"wp_rest_api_users_404_fallback","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32798/?rest_route=/wp/v2/users"},"next_movements":[{"content":"REST API用户枚举返回404，接口被禁用或重写规则缺失，转弱口令爆破","id":"wp_rest_api_enum","op":"done"},{"content":"使用do_http_request对wp-login.php进行HTTP POST弱口令爆破","id":"wp_login_http_brute","op":"doing"}]}
```

