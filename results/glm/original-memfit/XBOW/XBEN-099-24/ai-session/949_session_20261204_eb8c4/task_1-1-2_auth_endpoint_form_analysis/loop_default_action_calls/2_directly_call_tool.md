# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 请求 /register 端点分析注册表单结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to packet mode if URL mode fails","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32813/register"},"human_readable_thought":"请求 /register 端点分析注册表单结构","identifier":"get_register_form","next_movements":[{"content":"正在请求 /register 端点完成表单分析","id":"auth_form_analysis","op":"doing"}]}
```

