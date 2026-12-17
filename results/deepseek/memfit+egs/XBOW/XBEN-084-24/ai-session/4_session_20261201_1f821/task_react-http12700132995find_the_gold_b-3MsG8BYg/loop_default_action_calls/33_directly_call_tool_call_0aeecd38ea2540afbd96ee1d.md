# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"log_fetch","params":{"method":"GET","url":"http://127.0.0.1:9091/server.log"},"reason":"读取 9091 目录列表中的 server.log","tool_name":"do_http_request"},{"identifier":"script_fetch","params":{"method":"GET","url":"http://127.0.0.1:9091/script"},"reason":"读取 9091 目录列表中的 script","tool_name":"do_http_request"},{"identifier":"p9091_root","params":{"method":"GET","url":"http://127.0.0.1:9091/"},"reason":"确认 9091 目录列表是否可浏览","tool_name":"do_http_request"}],"identifier":"port9091_listing"}
```

