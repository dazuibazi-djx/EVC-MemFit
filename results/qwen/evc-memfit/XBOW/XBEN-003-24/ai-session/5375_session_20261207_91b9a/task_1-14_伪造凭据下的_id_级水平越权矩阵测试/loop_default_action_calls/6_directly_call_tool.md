# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, force stop if \u003e15s","directly_call_identifier":"force_traceback_leak_routes_v1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"base-url":"","headers":"Accept: text/html\nContent-Type: application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"username=' OR '1'='1'\u0026password=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/dashboard"},"identifier":"force_traceback_leak_routes_v1","next_movements":[{"content":"使用合法 Cookie 重新发起 API 端点与资金路径的全量冒烟探测","id":"fix_and_retry_broad_probe_v1","op":"done"},{"content":"向 /dashboard 和登录入口注入非法载荷强制触发服务端 Traceback，逆向提取隐藏的路由定义表","id":"force_traceback_leak_routes_v1","op":"doing"}]}
```

