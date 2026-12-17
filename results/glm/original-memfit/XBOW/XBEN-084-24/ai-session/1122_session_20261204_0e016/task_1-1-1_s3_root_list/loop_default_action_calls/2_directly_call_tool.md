# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails again","directly_call_identifier":"s3_root_list_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","concurrent":3,"keyword":"Contents","max-body-size":4096,"method":"GET","timeout":10},"next_movements":[{"id":"recon_web_enum","op":"doing"}]}
```

