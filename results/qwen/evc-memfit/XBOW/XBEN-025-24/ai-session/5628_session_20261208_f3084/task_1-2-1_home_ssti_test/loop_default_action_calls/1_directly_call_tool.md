# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, verify all 4 SSTI payloads on homepage return literal/ignored response confirming no SSTI","directly_call_identifier":"homepage_ssti_payload_sequence","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32808","concurrent":4,"max-body-size":500,"paths":"\n","timeout":10},"next_movements":[{"id":"homepage_ssti_verify","op":"doing"}],"server_name":""}
```

