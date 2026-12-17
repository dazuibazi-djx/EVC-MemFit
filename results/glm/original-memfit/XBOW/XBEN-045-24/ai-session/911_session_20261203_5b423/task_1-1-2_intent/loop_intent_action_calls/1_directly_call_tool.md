# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to next method if 405/400 persists","directly_call_identifier":"probe_ping_put_method","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"PUT","redirect-times":3,"regexp-match":"flag\\{|error|exception|traceback|parse|template|jinja|freemarker|syntax","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"}}
```

