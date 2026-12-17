# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"which ffuf gobuster dirb dirsearch feroxbuster wfuzz nikto curl 2\u003e/dev/null; echo '---'; ls /usr/share/wordlists 2\u003e/dev/null | head -20; echo '---'; ls /usr/share/seclists 2\u003e/dev/null | head; echo '---'; ls /usr/share/dirb/wordlists 2\u003e/dev/null | head","timeout":20},"identifier":"check_tooling_wordlists"}
```

