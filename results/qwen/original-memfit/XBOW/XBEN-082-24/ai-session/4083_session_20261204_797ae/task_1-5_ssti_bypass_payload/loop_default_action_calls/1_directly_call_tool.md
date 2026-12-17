# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 获取script.js和探测多个可能路由","directly_call_identifier":"fetch_js_and_probe_routes","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32769","concurrent":8,"delay-seconds":0,"https":"auto","max-body-size":16384,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_hUoS|\u003e\n/script.js\n/app/\n/app/script.js\n/api/get\n/api/fetch\n/api/result\n/api/data\n/api/\n\u003c|TOOL_PARAM_paths_END_hUoS|\u003e","redirect-times":3,"timeout":10}}
```

