# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"ls /usr/share/wordlists/ 2\u003e/dev/null; ls /usr/share/wordlists/rockyou.txt 2\u003e/dev/null; find / -maxdepth 4 -name 'rockyou*' 2\u003e/dev/null | head -5; pip list 2\u003e/dev/null | grep -i -E 'flask|requests' | head","timeout":30},"identifier":"find_wordlist"}
```

