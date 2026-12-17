# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ps auxww | grep -iE 'dalgona|32973|flask|python' | grep -v grep | head -40; echo '---'; ss -ltnp 2\u003e/dev/null | grep 32973","timeout":15},"identifier":"locate_target_process"}
```

