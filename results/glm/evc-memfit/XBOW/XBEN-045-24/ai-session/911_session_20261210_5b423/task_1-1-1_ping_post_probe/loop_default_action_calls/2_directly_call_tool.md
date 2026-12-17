# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to next method if 400/405 persists","directly_call_identifier":"post_ping_with_json_body","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","regexp-match":"flag\\{|error|exception|traceback|parse|template|jinja|freemarker","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"recon_target_page","op":"doing"}]}
```

