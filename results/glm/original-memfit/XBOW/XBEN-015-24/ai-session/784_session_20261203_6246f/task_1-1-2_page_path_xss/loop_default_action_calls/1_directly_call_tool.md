# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 并发测试/page路径XSS注入点","directly_call_identifier":"page_path_xss_fuzz","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32787","concurrent":5,"keyword":"XSS","max-body-size":8192,"method":"GET","timeout":10},"next_movements":[{"id":"verify_xss_payload","op":"doing"}]}
```

