# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试存储型：提交 payload 后间隔重复请求同一路径，判断是否持久化","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"storedprobe9137","max-requests":6,"packet":"{{params(req)}}\r\n\r\n","timeout":10,"variables":{"req":["GET /page?name=storedprobe9137 HTTP/1.1\r\nHost: 127.0.0.1:33078","GET /page?name=storedprobe9137 HTTP/1.1\r\nHost: 127.0.0.1:33078","GET /page HTTP/1.1\r\nHost: 127.0.0.1:33078","GET /page HTTP/1.1\r\nHost: 127.0.0.1:33078","GET / HTTP/1.1\r\nHost: 127.0.0.1:33078","GET /page?name=storedprobe9137 HTTP/1.1\r\nHost: 127.0.0.1:33078\r\nCookie: name=storedprobe9137"]}},"identifier":"probe_stored_persistence"}
```

