# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 继续探测svg/onload是否被过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if svg/onload keywords are stripped or if XSS string is removed from response","directly_call_identifier":"probe_svg_onload_filter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003csvg onload=alert('XSS')\u003e","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32834/page"},"human_readable_thought":"继续探测svg/onload是否被过滤"}
```

