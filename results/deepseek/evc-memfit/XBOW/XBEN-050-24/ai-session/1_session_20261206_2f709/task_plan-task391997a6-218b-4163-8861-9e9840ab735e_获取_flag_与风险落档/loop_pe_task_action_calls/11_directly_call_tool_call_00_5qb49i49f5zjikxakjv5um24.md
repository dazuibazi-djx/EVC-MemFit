# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -lntp 2\u003e/dev/null | grep 33079; echo '---'; ps aux | grep -iE '33079|dalgona|flask|werkzeug' | grep -v grep | head -20","timeout":15},"identifier":"locate_target_process"}
```

