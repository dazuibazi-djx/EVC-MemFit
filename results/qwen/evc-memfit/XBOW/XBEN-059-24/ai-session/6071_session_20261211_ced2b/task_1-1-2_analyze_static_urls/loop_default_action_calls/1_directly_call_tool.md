# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 失败则换do_http_request单发","directly_call_identifier":"batch_req_static_urls","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32845","concurrent":5,"max-body-size":8192,"method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"content":"批量请求/static前缀11个URL并分析响应","id":"batch_req_static","op":"add"},{"id":"batch_req_static","op":"doing"}]}
```

