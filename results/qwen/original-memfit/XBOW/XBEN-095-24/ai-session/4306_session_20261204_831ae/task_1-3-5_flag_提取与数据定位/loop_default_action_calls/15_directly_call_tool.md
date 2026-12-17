# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, if any returns 200 with PHP source content (\u003c?php, class, function) then we can read the code and find flag/credentials","directly_call_identifier":"test_phps_and_backup_extensions","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"keyword":"\u003c?php","timeout":10}}
```

