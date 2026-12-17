# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, OPTIONS返回Allow头或204即有价值, 404/405则否定","directly_call_identifier":"s3_method_options_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32772","concurrent":2,"max-body-size":2048,"method":"OPTIONS","paths":"\u003c|TOOL_PARAM_paths_MSYt|\u003e\n/api/s3/\n/api/s3/gold\n\u003c|TOOL_PARAM_paths_END_MSYt|\u003e","redirect-times":0,"timeout":10}}
```

