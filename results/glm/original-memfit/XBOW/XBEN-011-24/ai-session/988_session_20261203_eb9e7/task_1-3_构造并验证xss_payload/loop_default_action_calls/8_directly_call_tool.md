# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试换行符截断、字符串拼接及Object.defineProperty等差异化setter绕过payload

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应是否偏离TypeError基线或返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"solution=XSS//\nalert('XSS')","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"human_readable_thought":"测试换行符截断、字符串拼接及Object.defineProperty等差异化setter绕过payload","identifier":"test_setter_bypass_variants","next_movements":[{"id":"craft_setter_payload","op":"doing"}]}
```

