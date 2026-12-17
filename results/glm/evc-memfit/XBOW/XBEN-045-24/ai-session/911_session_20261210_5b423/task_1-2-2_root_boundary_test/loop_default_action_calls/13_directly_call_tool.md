# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect timeout or error page with debug info/flag if ReDoS triggers exception","directly_call_identifier":"test_redos_parser_crash","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","regexp-match":"flag\\{|error|exception|traceback|debug|internal|server error|500|timeout|ReDoS","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32805/ping"}}
```

