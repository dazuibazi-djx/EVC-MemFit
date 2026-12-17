# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证index.css的MIME类型与参数回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 请求CSS文件及带参变体","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32811","concurrent":2,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":4096,"method":"GET","redirect-times":3,"timeout":10},"human_readable_thought":"验证index.css的MIME类型与参数回显","identifier":"index_css_context_check","next_movements":[{"id":"index_css_context_check","op":"doing"}]}
```

