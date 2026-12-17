# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec e741bfc9bcfe sh -c 'curl -s -m 3 -o /dev/null -w \"p5001=%{http_code}\\n\" http://127.0.0.1:5001/ ; curl -s -m 3 -o /dev/null -w \"p5000=%{http_code}\\n\" http://127.0.0.1:5000/' 2\u003e\u00261","timeout":20},"identifier":"verify_temp_instance_stopped"}
```

