# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量请求8个常规静态资源及CSS参数解析测试，检查MIME类型与内容。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察静态资源的Content-Type与内容","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32868","concurrent":10,"keyword":"XSS","max-body-size":2048,"timeout":10},"human_readable_thought":"批量请求8个常规静态资源及CSS参数解析测试，检查MIME类型与内容。","identifier":"batch_regular_static_check","next_movements":[]}
```

