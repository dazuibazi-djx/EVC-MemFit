# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, look for Set-Cookie, X-Flag, or any custom header; also check if body differs with show-request","directly_call_identifier":"check_response_headers_full","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"solution=alert('XSS')","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32850/page"}}
```

