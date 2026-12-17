# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"retry_home_x6","params":{"concurrent":1,"delay-seconds":15,"fuzztag":true,"max-requests":6,"timeout":10,"url":"http://127.0.0.1:33086/{{repeat(6)}}"},"reason":"对首页做 6 次、间隔 15 秒的可用性重试，记录每次状态码或传输错误","tool_name":"do_http_request"},{"identifier":"retry_starttime_x6","params":{"concurrent":1,"delay-seconds":15,"fuzztag":true,"max-requests":6,"timeout":10,"url":"http://127.0.0.1:33086/starttime{{repeat(6)}}"},"reason":"对 /starttime 做 6 次、间隔 15 秒重试，恢复时记录启动时间戳","tool_name":"do_http_request"}],"identifier":"availability_retry_6x"}
```

