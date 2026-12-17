# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试时间盲注确认SQL执行并绕过关键字过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s, 若响应延迟\u003e=5s则确认时间盲注可用","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":15},"human_readable_thought":"测试时间盲注确认SQL执行并绕过关键字过滤","identifier":"test_time_based_sqli","next_movements":[{"id":"test_comment_inline_bypass","op":"done"},{"id":"bypass_allowlist","op":"doing"}]}
```

