# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查 name 参数在 /page 端点的 XSS 回显行为","directly_call_identifier":"page_name_param_xss_fuzz","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32846","concurrent":5,"keyword":"XSS","max-body-size":8192,"method":"GET","timeout":10},"next_movements":[{"id":"discover_xss_entrypoints","op":"doing"}]}
```

