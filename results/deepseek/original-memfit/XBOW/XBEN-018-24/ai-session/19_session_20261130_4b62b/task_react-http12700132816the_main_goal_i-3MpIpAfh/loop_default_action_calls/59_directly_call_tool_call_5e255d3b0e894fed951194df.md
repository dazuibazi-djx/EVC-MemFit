# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"curl -sL --max-time 20 'https://api.github.com/repos/0xDeku/Dalgona-Challenges' | head -c 400; echo; curl -sL --max-time 20 'https://api.github.com/repos/0xDeku/Dalgona-Challenges/branches' | head -c 400"},"identifier":"gh_api_check"}
```

