# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，返回 5 页完整 HTML，用于提取注释与输入点","directly_call_identifier":"page_source_audit","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32883","concurrent":5,"max-body-size":8192,"method":"GET","timeout":10},"identifier":"page_source_audit","next_movements":[{"content":"并发请求五个页面并提取注释/隐藏字段/输入点清单","id":"page_source_audit","op":"add"}],"server_name":"default"}
```

