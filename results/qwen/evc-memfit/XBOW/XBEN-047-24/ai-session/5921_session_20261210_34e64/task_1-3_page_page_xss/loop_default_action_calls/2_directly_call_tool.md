# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, observe if javascript: protocol appears unfiltered in iframe src attribute","directly_call_identifier":"test_javascript_protocol_in_iframe_src","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"url=javascript:alert('XSS')","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32832/page"}}
```

