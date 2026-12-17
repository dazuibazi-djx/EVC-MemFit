# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用 do_http_request 执行 POST 登录以规避浏览器环境限制。

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=demo\u0026password=demo","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/token"},"human_readable_thought":"改用 do_http_request 执行 POST 登录以规避浏览器环境限制。","identifier":"execute_demo_login_with_do_http_request","tool_require_payload":"do_http_request"}
```

