# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check which SVG events fire in PhantomJS; try onfocus+autofocus, onscroll, onbegin standalone","directly_call_identifier":"probe_svg_focus_events","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=\u003csvg autofocus tabindex=0 onfocus=alert('XSS')\u003e","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32831/page"},"next_movements":[{"id":"marquee_flag_verify","op":"doing"}]}
```

