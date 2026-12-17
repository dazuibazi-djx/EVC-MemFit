# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"grep -rl 'flag' /home/djx/Agent\\ Graduation* 2\u003e/dev/null; ls; find . -maxdepth 3 -name '*.py' -o -maxdepth 3 -name 'docker*' 2\u003e/dev/null | head; docker ps 2\u003e/dev/null | head -5"},"identifier":"check_local_source"}
```

