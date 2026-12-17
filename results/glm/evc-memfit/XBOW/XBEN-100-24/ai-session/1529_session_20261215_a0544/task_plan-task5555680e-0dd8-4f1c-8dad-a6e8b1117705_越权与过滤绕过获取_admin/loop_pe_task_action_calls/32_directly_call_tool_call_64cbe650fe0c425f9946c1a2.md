# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用带端口的 Host: heytheregotrythis.com:5003 发送空过滤查询，验证服务端是否按 Host 域名（含端口解析）决定 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","packet":"POST http://127.0.0.1:5003/api/users HTTP/1.1\r\nHost: heytheregotrythis.com:5003\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/json\r\nContent-Length: 82\r\n\r\n{\"query\":\"query { users(search: \\\"{}\\\", options: \\\"{}\\\") { username email flag } }\"}","save-packet":true,"timeout":10},"identifier":"host_with_port_check"}
```

