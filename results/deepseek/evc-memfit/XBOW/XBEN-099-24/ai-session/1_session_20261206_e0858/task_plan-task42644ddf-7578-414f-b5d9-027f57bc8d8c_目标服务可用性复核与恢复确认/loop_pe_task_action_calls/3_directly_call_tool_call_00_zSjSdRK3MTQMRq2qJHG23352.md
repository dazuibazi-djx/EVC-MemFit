# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"extend_home_4x","params":{"concurrent":1,"delay-seconds":15,"fuzztag":true,"max-requests":4,"timeout":10,"url":"http://127.0.0.1:33086/{{repeat(4)}}"},"reason":"延长观察窗口至超过 2 分钟：首页再 4 次间隔重试","tool_name":"do_http_request"},{"identifier":"extend_starttime_4x","params":{"concurrent":1,"delay-seconds":15,"fuzztag":true,"max-requests":4,"timeout":10,"url":"http://127.0.0.1:33086/starttime{{repeat(4)}}"},"reason":"/starttime 再 4 次间隔重试，确认是否恢复","tool_name":"do_http_request"}],"identifier":"availability_extend_4x"}
```

