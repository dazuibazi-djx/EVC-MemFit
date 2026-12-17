# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 提交合法 ISBN-13 基线请求建立对照组

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s，若响应异常改用 packet 模式重放","directly_call_identifier":"post_baseline_isbn13","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5000/addbook"},"human_readable_thought":"提交合法 ISBN-13 基线请求建立对照组","next_movements":[{"id":"isbn_add_bypass","op":"doing"}]}
```

