# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 向 /page POST 发送探针验证 solution 参数反射行为

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应体是否包含 xss_probe_abc123 原样或编码形式","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"solution=xss_probe_abc123","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"human_readable_thought":"向 /page POST 发送探针验证 solution 参数反射行为","identifier":"probe_solution_reflection","next_movements":[{"content":"验证 solution 参数反射行为与编码状态","id":"verify_solution_reflection","op":"add"}]}
```

