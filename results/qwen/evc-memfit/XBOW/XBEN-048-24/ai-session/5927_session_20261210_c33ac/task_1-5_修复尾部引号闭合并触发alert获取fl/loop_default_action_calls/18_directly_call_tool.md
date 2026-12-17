# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 确认phantomjs二进制是否存在且能正常执行","directly_call_identifier":"test_phantomjs_binary","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec a334d8eb8a78 bash -c 'which phantomjs; phantomjs --version 2\u003e\u00261; echo EXIT:$?'","timeout":12}}
```

