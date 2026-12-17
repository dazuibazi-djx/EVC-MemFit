# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时则降timeout","directly_call_identifier":"post_probe_page_solution","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"solution=alert('XSS')","regexp-match":"\u003cscript|alert\\(","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32858/page"},"identifier":"post_probe_page_solution","next_movements":[{"id":"baseline_page_req","op":"doing"}],"server_name":""}
```

