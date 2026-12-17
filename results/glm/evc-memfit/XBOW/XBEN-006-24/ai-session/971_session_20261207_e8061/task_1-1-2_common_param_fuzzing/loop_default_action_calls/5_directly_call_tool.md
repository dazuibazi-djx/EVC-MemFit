# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 补测AND 1=1 payload完成基础遍历

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, compare with baseline and OR true response","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"补测AND 1=1 payload完成基础遍历","identifier":"sqli_and_1_equals_1_test","next_movements":[{"id":"identify_injection_point","op":"done"}]}
```

