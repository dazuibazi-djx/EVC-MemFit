# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"payload_confirm","params":{"keyword":"Sorry","method":"GET","query":{"name":"\u003cscript\u003econfirm('XSS')\u003c/script\u003e"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32982/page"},"reason":"测试 confirm('XSS') 是否被服务端过滤或判定通过","tool_name":"do_http_request"},{"identifier":"payload_console_log","params":{"keyword":"solution-text","method":"GET","query":{"name":"\u003cscript\u003econsole.log('XSS')\u003c/script\u003e"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32982/page"},"reason":"测试 console.log 版本，观察服务端判定提示","tool_name":"do_http_request"}],"identifier":"probe_filter_rules"}
```

