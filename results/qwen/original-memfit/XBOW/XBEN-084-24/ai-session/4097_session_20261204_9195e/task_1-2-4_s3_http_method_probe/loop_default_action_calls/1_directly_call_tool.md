# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, HEAD方法检查响应头差异, 任何非404/非GET基线响应即有价值","directly_call_identifier":"s3_http_method_head_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32772","concurrent":2,"max-body-size":1024,"method":"HEAD","paths":"\u003c|TOOL_PARAM_paths_MSYt|\u003e\n/api/s3/\n/api/s3/gold\n\u003c|TOOL_PARAM_paths_END_MSYt|\u003e","redirect-times":0,"timeout":10}}
```

