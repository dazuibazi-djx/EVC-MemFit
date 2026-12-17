# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举 /page 的方法变体与其它关卡参数，确认输入点数量","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"keyword":"probe9137","max-requests":8,"packet":"{{params(req)}}\r\n\r\n","timeout":10,"variables":{"req":["POST /page HTTP/1.1\r\nHost: 127.0.0.1:33078\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 13\r\n\r\nname=probe9137","POST /page?name=probe9137 HTTP/1.1\r\nHost: 127.0.0.1:33078\r\nContent-Length: 0","GET /page?name=probe9137\u0026submit=Submit HTTP/1.1\r\nHost: 127.0.0.1:33078","GET /page?name=probe9137\u0026name2=probe9137 HTTP/1.1\r\nHost: 127.0.0.1:33078","GET /page/?name=probe9137 HTTP/1.1\r\nHost: 127.0.0.1:33078","GET /page?name=probe9137%00 HTTP/1.1\r\nHost: 127.0.0.1:33078","GET /page?name[]=probe9137 HTTP/1.1\r\nHost: 127.0.0.1:33078","GET /page?Name=probe9137 HTTP/1.1\r\nHost: 127.0.0.1:33078"]}},"identifier":"probe_page_variants"}
```

