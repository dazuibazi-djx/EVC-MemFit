# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 nginx 路径混淆测试 /app 前缀代理与 8081 server：并发试 /app../、双斜杠、编码路径等经典 nginx off-by-slash 与 merge_slashes 差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":300,"max-requests":12,"url":"http://127.0.0.1:32887{{params(p)}}","variables":{"p":["/app../api/get","/app../script","/app/api/../api/get","/app/%2e%2e/script","/app/..%2fscript","/app//script","//app/script","/app./script","/app%2f/script","/app;/script","/app/%2f/script","/app..;"]}},"identifier":"nginx_offby_slash"}
```

