# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"home_third","params":{"max-body-size":2048,"timeout":10,"url":"http://127.0.0.1:33086/"},"reason":"再次确认首页是否恢复","tool_name":"do_http_request"},{"identifier":"info_third","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/info"},"reason":"获取 /info 应用说明","tool_name":"do_http_request"},{"identifier":"starttime_third","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/starttime"},"reason":"获取 /starttime 启动时间戳","tool_name":"do_http_request"}],"identifier":"retry_home_third"}
```

