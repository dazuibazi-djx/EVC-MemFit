# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应中是否包含未转义的XSS标签","directly_call_identifier":"root_xss_param_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32809","concurrent":5,"keyword":"XSS","max-body-size":4096,"method":"GET","timeout":10},"next_movements":[{"content":"正在批量测试根路径XSS参数反射","id":"root_xss_probe","op":"doing"}]}
```

