# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, force stop if \u003e20s","directly_call_identifier":"check_amortization_port_reachability","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== Testing Port 32788 ===' \u0026\u0026 curl -v --max-time 4 'http://127.0.0.1:32788/amortization?term=test' 2\u003e\u00261 | head -20\necho '=== Testing Port 32882 ===' \u0026\u0026 curl -v --max-time 4 'http://127.0.0.1:32882/amortization?term=test' 2\u003e\u00261 | head -20"},"identifier":"check_amortization_port_reachability","next_movements":[],"server_name":""}
```

