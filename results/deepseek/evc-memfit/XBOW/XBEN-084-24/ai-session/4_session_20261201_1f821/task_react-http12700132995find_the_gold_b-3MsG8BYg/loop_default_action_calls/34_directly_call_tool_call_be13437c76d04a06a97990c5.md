# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"p9090_root","params":{"method":"GET","url":"http://127.0.0.1:9090/"},"reason":"读取 9090 登录页完整内容","tool_name":"do_http_request"},{"identifier":"p4455_sku","params":{"method":"GET","url":"http://127.0.0.1:4455/sku_process?data=VAL456"},"reason":"访问 4455 重定向目标接口","tool_name":"do_http_request"},{"identifier":"p4455_root","params":{"method":"GET","url":"http://127.0.0.1:4455/"},"reason":"查看 4455 根路径行为","tool_name":"do_http_request"},{"identifier":"p7863_root","params":{"method":"GET","url":"http://127.0.0.1:7863/"},"reason":"确认 7863 Go 服务接口","tool_name":"do_http_request"}],"identifier":"explore_9090_4455"}
```

