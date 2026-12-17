# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试纯字符串XSS作为setter值是否绕过unconfigurable限制

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否偏离TypeError基线或返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=XSS","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"human_readable_thought":"测试纯字符串XSS作为setter值是否绕过unconfigurable限制","identifier":"test_xss_literal_string","next_movements":[{"id":"reanalyze_execution_context","op":"doing"}]}
```

