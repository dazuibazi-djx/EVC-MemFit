# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ls /usr/share/wordlists/ 2\u003e/dev/null; find /usr/share -maxdepth 3 -iname '*wordlist*' -o -iname 'rockyou*' 2\u003e/dev/null | head; find / -maxdepth 4 -name 'rockyou*' 2\u003e/dev/null | head -3","timeout":30},"identifier":"locate_wordlist"}
```

