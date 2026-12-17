# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to use_browser if Set-Cookie missing","directly_call_identifier":"login_extract_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=test","redirect-times":5,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32793/"},"next_movements":[{"id":"fuzz_with_session_cookie","op":"doing"}]}
```

