# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"flag","max-requests":12,"packet":"GET /page?name={{params(v)}} HTTP/1.1\r\nHost: 127.0.0.1:33082\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/83.0.4103.116\r\nReferer: http://127.0.0.1:33082/page\r\n\r\n","timeout":10,"variables":{"v":["flag","\u003cscript\u003e","\u003cimg src=x onerror=alert('XSS')\u003e","xss7"]}},"identifier":"probe_with_referer"}
```

