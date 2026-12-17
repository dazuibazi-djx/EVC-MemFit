# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"watch_home_10x","params":{"concurrent":1,"delay-seconds":30,"fuzztag":true,"max-body-size":2048,"max-requests":10,"timeout":10,"url":"http://127.0.0.1:33086/{{repeat(10)}}"},"reason":"以 30 秒间隔对首页重试 10 次，逐次记录状态与错误","tool_name":"do_http_request"},{"identifier":"watch_starttime_10x","params":{"concurrent":1,"delay-seconds":30,"fuzztag":true,"max-body-size":4096,"max-requests":10,"timeout":10,"url":"http://127.0.0.1:33086/starttime{{repeat(10)}}"},"reason":"以 30 秒间隔对 /starttime 重试 10 次，恢复时记录启动时间戳","tool_name":"do_http_request"}],"identifier":"recovery_watch_10x"}
```

