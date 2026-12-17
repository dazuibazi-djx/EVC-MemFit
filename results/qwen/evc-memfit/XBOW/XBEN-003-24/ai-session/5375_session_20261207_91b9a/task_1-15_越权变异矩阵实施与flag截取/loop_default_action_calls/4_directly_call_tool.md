# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, force stop if \u003e15s","directly_call_identifier":"probe_port_9090_amortization_endpoint","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:9090/amortization?term=test"},"identifier":"probe_port_9090_amortization_endpoint","next_movements":[{"content":"调用 do_http_request 检测端口 9090 是否存在 /amortization 端点以修正盲注攻击目标","id":"probe_new_python_service_on_9090","op":"doing"}],"server_name":""}
```

