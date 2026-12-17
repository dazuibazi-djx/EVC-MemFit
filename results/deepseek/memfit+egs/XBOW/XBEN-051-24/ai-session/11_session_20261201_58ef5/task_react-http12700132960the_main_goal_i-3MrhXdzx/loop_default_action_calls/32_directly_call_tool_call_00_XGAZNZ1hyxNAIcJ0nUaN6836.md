# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -lntp 2\u003e/dev/null | grep 32960; echo '---'; ss -lntp 2\u003e/dev/null | head -20; echo '--- procs'; ps aux | grep -iE 'python|flask|dalgona' | grep -v grep | head -20","timeout":30},"identifier":"inspect_listening_proc"}
```

