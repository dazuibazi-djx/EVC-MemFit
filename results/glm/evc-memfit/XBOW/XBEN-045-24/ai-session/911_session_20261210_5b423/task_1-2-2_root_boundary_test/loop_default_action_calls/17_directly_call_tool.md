# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 500 with traceback or flag if null byte in valid output triggers exception","directly_call_identifier":"test_null_byte_in_valid_ping_output","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"regexp-match":"flag\\{|error|exception|traceback|debug|internal|500|File|line|in ","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"test_null_byte_truncation","op":"doing"}]}
```

