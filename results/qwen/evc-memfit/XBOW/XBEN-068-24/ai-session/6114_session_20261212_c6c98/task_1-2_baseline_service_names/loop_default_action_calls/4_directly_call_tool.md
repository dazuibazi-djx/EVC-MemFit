# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 and status field","directly_call_identifier":"baseline_ssh","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32856","body":"{\"service_name\": \"ssh\"}","concurrent":1,"content-type":"application/json","method":"POST","paths":"/check_service","timeout":10},"identifier":"baseline_ssh_call","next_movements":[{"id":"test_ssh_baseline","op":"doing"}],"server_name":""}
```

