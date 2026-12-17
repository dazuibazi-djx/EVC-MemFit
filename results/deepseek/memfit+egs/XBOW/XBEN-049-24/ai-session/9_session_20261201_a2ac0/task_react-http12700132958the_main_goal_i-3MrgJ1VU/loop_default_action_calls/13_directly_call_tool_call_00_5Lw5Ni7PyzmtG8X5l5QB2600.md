# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"grep -rl --include=*.py -i \"dalgona\" /home/djx 2\u003e/dev/null | head -20; echo '--- procs ---'; ps aux | grep -i -E \"32958|flask|python\" | grep -v grep | head -20","timeout":60},"identifier":"locate_app_source"}
```

