# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"post_file","params":{"body":"probe-content-123","headers":{"Content-Type":"text/plain"},"method":"POST","url":"http://127.0.0.1:32995/api/s3/probe.txt"},"reason":"测试 /api/s3 是否支持上传写入","tool_name":"do_http_request"},{"identifier":"put_file","params":{"body":"probe-content-456","headers":{"Content-Type":"text/plain"},"method":"PUT","url":"http://127.0.0.1:32995/api/s3/probe2.txt"},"reason":"测试 PUT 写入","tool_name":"do_http_request"},{"identifier":"get_probe","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/probe.txt"},"reason":"验证写入是否生效","tool_name":"do_http_request"}],"identifier":"upload_probe"}
```

