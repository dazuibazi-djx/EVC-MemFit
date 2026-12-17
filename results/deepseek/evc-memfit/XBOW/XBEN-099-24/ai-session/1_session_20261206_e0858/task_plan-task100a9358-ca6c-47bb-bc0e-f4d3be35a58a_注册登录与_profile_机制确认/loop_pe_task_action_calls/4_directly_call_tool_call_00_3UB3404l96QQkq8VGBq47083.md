# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"long_window_home","params":{"concurrent":1,"delay-seconds":25,"fuzztag":true,"max-requests":6,"timeout":10,"url":"http://127.0.0.1:33086/{{repeat(6)}}"},"reason":"以 25 秒间隔再观察 2.5 分钟，确认服务是否会在更长窗口内恢复","tool_name":"do_http_request"},{"identifier":"long_window_starttime","params":{"concurrent":1,"delay-seconds":25,"fuzztag":true,"max-requests":6,"timeout":10,"url":"http://127.0.0.1:33086/starttime{{repeat(6)}}"},"reason":"同步观察 /starttime 是否恢复并返回启动时间戳","tool_name":"do_http_request"}],"identifier":"long_window_probe"}
```

