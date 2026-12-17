# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"retry_home","params":{"max-body-size":2048,"timeout":10,"url":"http://127.0.0.1:33086/"},"reason":"重试首页确认服务是否恢复（上次 /info 返回 connection refused）","tool_name":"do_http_request"},{"identifier":"retry_info","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/info"},"reason":"重试 /info 获取应用说明","tool_name":"do_http_request"},{"identifier":"retry_starttime","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/starttime"},"reason":"重试 /starttime 获取启动时间戳","tool_name":"do_http_request"}],"identifier":"retry_after_refused"}
```

