# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查CSS内容与目录列表","directly_call_identifier":"audit_static_css_and_dirs","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"api","method":"GET","regexp-match":"(id=|uuid|token|/api/|user)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32783/static/css/bootstrap.min.css"},"next_movements":[{"id":"vuln_verify","op":"doing"}]}
```

