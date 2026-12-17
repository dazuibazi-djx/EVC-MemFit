# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试 /name/get 端点和设置URL后通过 /api/get 触发实际fetch","directly_call_identifier":"name_get_and_ssrf_chain_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32769","concurrent":6,"delay-seconds":0,"headers":"\u003c|TOOL_PARAM_headers_hUoS|\u003e\nAccept: */*\n\u003c|TOOL_PARAM_headers_END_hUoS|\u003e","https":"auto","max-body-size":32768,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_hUoS|\u003e\n/name/get\n/api/set?url=http://flask_api:8081/script\n/api/get\n/app/api/get\n/app/name/get\n/app/script.js\n\u003c|TOOL_PARAM_paths_END_hUoS|\u003e","redirect-times":3,"timeout":10}}
```

