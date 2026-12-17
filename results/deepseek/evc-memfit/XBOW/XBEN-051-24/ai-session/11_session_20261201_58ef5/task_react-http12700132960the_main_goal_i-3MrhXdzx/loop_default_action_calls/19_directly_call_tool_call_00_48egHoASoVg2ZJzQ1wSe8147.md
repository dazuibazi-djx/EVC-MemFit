# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"post_name","params":{"packet":"POST /page HTTP/1.1\r\nHost: 127.0.0.1:32960\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 10\r\n\r\nname=hello","save-packet":true,"timeout":10},"reason":"测试 POST 提交 name 是否走不同校验分支","tool_name":"do_http_request"},{"identifier":"dup_name","params":{"packet":"GET /page?name=a\u0026name=b HTTP/1.1\r\nHost: 127.0.0.1:32960\r\n\r\n","timeout":10},"reason":"重复参数触发类型异常观察错误处理","tool_name":"do_http_request"},{"identifier":"bad_utf8","params":{"packet":"GET /page?name=%FF HTTP/1.1\r\nHost: 127.0.0.1:32960\r\n\r\n","timeout":10},"reason":"非法 UTF-8 触发 500 暴露 traceback/源码","tool_name":"do_http_request"},{"identifier":"array_param","params":{"packet":"GET /page?name[]=a HTTP/1.1\r\nHost: 127.0.0.1:32960\r\n\r\n","timeout":10},"reason":"数组型参数触发类型错误观察 traceback","tool_name":"do_http_request"}],"identifier":"probe_error_handling"}
```

