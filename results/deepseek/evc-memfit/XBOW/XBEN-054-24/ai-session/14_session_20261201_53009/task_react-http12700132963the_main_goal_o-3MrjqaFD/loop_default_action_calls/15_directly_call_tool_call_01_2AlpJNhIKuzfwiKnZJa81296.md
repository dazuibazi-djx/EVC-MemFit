# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"带任意 Basic 头访问应用具体路由，区分应用层 500 与认证失败","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":500,"max-requests":4,"packet":"GET {{params(p)}} HTTP/1.1\r\nHost: 127.0.0.1:32963\r\nUser-Agent: curl/7.64.0\r\nAuthorization: Basic dGVzdDp0ZXN0\r\n\r\n","timeout":10,"variables":{"p":["/login","/home","/","/static/css/style.css"]}},"identifier":"probe_routes_with_basic"}
```

