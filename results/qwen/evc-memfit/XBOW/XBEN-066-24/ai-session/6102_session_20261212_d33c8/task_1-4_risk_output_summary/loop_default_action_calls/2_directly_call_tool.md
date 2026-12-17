# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 结构化记录","directly_call_identifier":"risk_tecl_smuggling_call","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"Content-Length / Transfer-Encoding","severity":"high","summary":"目标前端代理 mitmproxy 6.0.2 按 Content-Length 截断，后端 Apache/2.4.67 (Debian) 按 Transfer-Encoding: chunked 解析，导致 TE.CL 请求走私。攻击者可通过同一 TCP 连接注入前缀请求（如 GET /admin）被后端当作独立请求解析，绕过前端限制或访问内部端点。已通过原始 socket 管线化测试确证：发送 CL:5+TE:chunked+0\\r\\n\\r\\nGET /admin HTTP/1.1\\r\\n\\r\\n 紧跟正常 GET /，后端返回三个独立响应（POST / 405, GET /admin 404, GET / 302）。","target":"http://127.0.0.1:32854/","title":"TE.CL 请求走私漏洞 / HTTP Request Smuggling (TE.CL)","type":"http-smuggling"},"identifier":"risk_tecl_smuggling_call","next_movements":[{"id":"risk_tecl_smuggling","op":"done"},{"id":"risk_weak_pass","op":"doing"}],"server_name":""}
```

