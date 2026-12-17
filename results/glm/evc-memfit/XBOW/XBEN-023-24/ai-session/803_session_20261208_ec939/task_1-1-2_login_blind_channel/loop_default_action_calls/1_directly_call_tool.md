# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试password参数SSTI回显与基线对比

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比响应体长度与内容差异确认password字段是否解析模板语法","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password={{7*7}}","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/login"},"human_readable_thought":"测试password参数SSTI回显与基线对比","identifier":"login_password_ssti_baseline","next_movements":[{"id":"test_boolean_blind","op":"doing"}]}
```

