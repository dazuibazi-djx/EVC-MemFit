# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, confirm payload reflects with HTML tags intact in value attribute; if response body shows injected img/svg tag outside attribute context, HTML injection is viable","directly_call_identifier":"html_attr_escape_payload_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=\"\u003e\u003cimg src=x onerror=alert(`XSS`)\u003e","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page"}}
```

