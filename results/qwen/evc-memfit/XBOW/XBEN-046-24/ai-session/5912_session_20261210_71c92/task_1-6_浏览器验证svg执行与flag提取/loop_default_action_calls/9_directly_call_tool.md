# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response changed after browser visited alert page (server might track state); also try alternate SVG payload format","directly_call_identifier":"check_page_after_browser_visit","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"name=\u003csvg onload=alert('XSS')\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32831/page"}}
```

