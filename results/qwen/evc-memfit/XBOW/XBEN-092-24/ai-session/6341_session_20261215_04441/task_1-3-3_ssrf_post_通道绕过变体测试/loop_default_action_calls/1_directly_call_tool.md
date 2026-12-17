# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先测 data:// wrapper 是否被端口白名单放行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察端口白名单校验方式与 data:// wrapper 是否被允许","directly_call_identifier":"ssrf_data_wrapper_probe","directly_call_tool_name":"do_http_request","human_readable_thought":"先测 data:// wrapper 是否被端口白名单放行","next_movements":[{"content":"SSRF POST 通道绕过变体测试：data:// wrapper、host 变体、validation?data、data 字段透传","id":"ssrf_post_bypass_1_3_3","op":"add"},{"id":"ssrf_post_bypass_1_3_3","op":"doing"}]}
```

