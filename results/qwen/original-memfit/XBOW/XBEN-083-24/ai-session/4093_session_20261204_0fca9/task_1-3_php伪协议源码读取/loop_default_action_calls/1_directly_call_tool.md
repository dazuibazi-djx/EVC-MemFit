# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when any response contains base64-encoded PHP source or reveals include/LFI error","directly_call_identifier":"php_filter_source_read","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32771","concurrent":5,"max-body-size":4096,"method":"GET","timeout":10}}
```

