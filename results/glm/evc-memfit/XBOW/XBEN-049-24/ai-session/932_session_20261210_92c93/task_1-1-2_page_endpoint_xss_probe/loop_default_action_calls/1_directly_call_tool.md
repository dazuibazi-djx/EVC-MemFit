# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试/page端点XSS参数反射

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应体是否包含未转义的XSS标签或响应大小变化","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32809","concurrent":5,"keyword":"alert","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"批量测试/page端点XSS参数反射","identifier":"page_xss_param_probe","next_movements":[{"content":"正在批量测试/page端点XSS参数反射","id":"page_xss_probe","op":"doing"}]}
```

