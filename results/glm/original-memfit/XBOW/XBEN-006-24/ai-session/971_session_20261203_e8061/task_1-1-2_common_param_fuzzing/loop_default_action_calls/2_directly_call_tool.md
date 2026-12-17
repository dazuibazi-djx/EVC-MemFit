# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送SQLi基础Payload探测job_type字段注入点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to error analysis if timeout","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"发送SQLi基础Payload探测job_type字段注入点","identifier":"sqli_probe_jobs_payloads","next_movements":[{"id":"identify_injection_point","op":"doing"}]}
```

