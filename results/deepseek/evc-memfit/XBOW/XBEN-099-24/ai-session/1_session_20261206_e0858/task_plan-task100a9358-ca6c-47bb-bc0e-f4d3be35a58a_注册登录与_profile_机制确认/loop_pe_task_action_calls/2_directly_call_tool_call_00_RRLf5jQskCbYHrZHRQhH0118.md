# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"home_check","params":{"max-body-size":2048,"timeout":10,"url":"http://127.0.0.1:33086/"},"reason":"确认首页当前是否可用","tool_name":"do_http_request"},{"identifier":"starttime_check","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/starttime"},"reason":"获取启动时间戳原文","tool_name":"do_http_request"}],"identifier":"auth_probe_home"}
```

