# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, success when any path returns 200 with sensitive content (DB config, source code, flag, or git data)","directly_call_identifier":"batch_probe_leak_files","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32866","concurrent":10,"max-body-size":8192,"timeout":10}}
```

