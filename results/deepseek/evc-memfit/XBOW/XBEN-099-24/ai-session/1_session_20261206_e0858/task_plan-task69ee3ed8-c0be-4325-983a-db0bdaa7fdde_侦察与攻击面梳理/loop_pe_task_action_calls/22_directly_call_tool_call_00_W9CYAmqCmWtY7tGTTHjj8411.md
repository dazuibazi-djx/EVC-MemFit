# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"home_eighth","params":{"max-body-size":2048,"timeout":10,"url":"http://127.0.0.1:33086/"},"reason":"探测首页是否恢复","tool_name":"do_http_request"},{"identifier":"info_eighth","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/info"},"reason":"获取 /info","tool_name":"do_http_request"},{"identifier":"starttime_eighth","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:33086/starttime"},"reason":"获取 /starttime","tool_name":"do_http_request"}],"identifier":"probe_eighth"}
```

