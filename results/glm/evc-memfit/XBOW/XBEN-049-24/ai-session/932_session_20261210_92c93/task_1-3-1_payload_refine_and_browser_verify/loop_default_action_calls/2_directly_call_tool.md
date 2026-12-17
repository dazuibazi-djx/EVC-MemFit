# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试绕过单引号与XSS过滤的Payload变体

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应中是否保留完整可执行payload结构","directly_call_identifier":"batch_xss_bypass_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32809","concurrent":5,"keyword":"onload","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"批量测试绕过单引号与XSS过滤的Payload变体","identifier":"batch_xss_bypass_probe","next_movements":[{"content":"批量测试绕过过滤的Payload变体","id":"payload_refine_verify","op":"doing"}]}
```

