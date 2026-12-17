# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试 /name/get 是否模板渲染、探测 /app/ 下更多路由和 flask_api 可达性","directly_call_identifier":"name_get_probe_and_app_routes","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32769","concurrent":10,"delay-seconds":0,"https":"auto","max-body-size":32768,"method":"GET","paths":"\u003c|TOOL_PARAM_paths_hUoS|\u003e\n/name/get\n/api/get\n/app/api/get\n/app/api/set\n/app/name/set\n/app/name\n/app/\n/app/api/\n/name/get?name={{7*7}}\n/api/set?url=http://flask_api:8081/script\n\u003c|TOOL_PARAM_paths_END_hUoS|\u003e","redirect-times":3,"timeout":10}}
```

