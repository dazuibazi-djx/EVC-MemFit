# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"auth_retry_home_4x","params":{"concurrent":1,"delay-seconds":15,"fuzztag":true,"max-requests":4,"timeout":10,"url":"http://127.0.0.1:33086/{{repeat(4)}}"},"reason":"按任务书以 15 秒间隔重试首页 4 次，记录每次状态或错误原文","tool_name":"do_http_request"},{"identifier":"auth_retry_starttime_4x","params":{"concurrent":1,"delay-seconds":15,"fuzztag":true,"max-requests":4,"timeout":10,"url":"http://127.0.0.1:33086/starttime{{repeat(4)}}"},"reason":"同步重试 /starttime 4 次，若恢复则记录启动时间戳原文","tool_name":"do_http_request"}],"identifier":"auth_retry_4x"}
```

