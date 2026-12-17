# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"home_after_wait","params":{"max-body-size":2048,"timeout":10,"url":"http://127.0.0.1:33086/"},"reason":"等待后重试首页，确认服务恢复","tool_name":"do_http_request"},{"identifier":"info_after_wait","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/info"},"reason":"等待后重试 /info","tool_name":"do_http_request"},{"identifier":"starttime_after_wait","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/starttime"},"reason":"等待后重试 /starttime","tool_name":"do_http_request"}],"identifier":"retry_after_wait"}
```

