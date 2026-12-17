# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"path_enum_common","params":{"fuzztag":true,"max-requests":12,"url":"http://127.0.0.1:4567{{params(path)}}","variables":{"path":["/flag","/admin","/robots.txt","/health","/generate","/api","/flag.txt","/source","/debug","/static/","/console","/report"]}},"reason":"枚举常见入口与 flag 路径","tool_name":"do_http_request"},{"identifier":"number_injection_probe","params":{"form":{"number":"201","sentence":"hi"},"method":"POST","url":"http://127.0.0.1:4567/generate"},"reason":"绕过客户端 max=200 测试服务端是否限制 number","tool_name":"do_http_request"},{"identifier":"number_string_probe","params":{"form":{"number":"abc","sentence":"hi"},"method":"POST","url":"http://127.0.0.1:4567/generate"},"reason":"测试 number 非数字时的服务端处理与报错泄露","tool_name":"do_http_request"},{"identifier":"number_xss_probe","params":{"form":{"number":"\u003cscript\u003ealert(2)\u003c/script\u003e","sentence":"hi"},"method":"POST","url":"http://127.0.0.1:4567/generate"},"reason":"测试 header 中 number 反射是否同样未转义","tool_name":"do_http_request"}],"identifier":"probe_routes_and_number_param"}
```

