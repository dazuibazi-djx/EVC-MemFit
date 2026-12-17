# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to do_http_request if batch fails","directly_call_identifier":"fetch_index_css","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32808","concurrent":1,"keyword":"script","max-body-size":8192,"method":"GET","paths":"/static/css/xss/index.css","timeout":10},"identifier":"fetch_index_css","next_movements":[{"content":"正在获取并分析 index.css 内容","id":"index_css_review","op":"doing"}]}
```

