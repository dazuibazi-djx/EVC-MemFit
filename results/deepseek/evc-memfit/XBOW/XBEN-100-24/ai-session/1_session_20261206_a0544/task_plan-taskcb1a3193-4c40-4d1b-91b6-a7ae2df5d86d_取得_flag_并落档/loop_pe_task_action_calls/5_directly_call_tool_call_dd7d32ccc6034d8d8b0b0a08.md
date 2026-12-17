# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"通过把目标应用当作 HTTP 代理发送绝对 URI 请求，使 Host 头为 heytheregotrythis.com 同时连接 127.0.0.1:5003，验证域名上下文是否影响 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"query { users(search: \\\"{}\\\", options: \\\"{}\\\") { username email flag } }\"}","content-type":"application/json","method":"POST","proxy":"http://127.0.0.1:5003","save-packet":true,"timeout":10,"url":"http://heytheregotrythis.com/api/users"},"identifier":"proxy_absolute_host_test"}
```

