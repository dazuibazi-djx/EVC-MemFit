# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; find hashcat binary and rockyou wordlist on system","directly_call_identifier":"check_hashcat_rockyou","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"which hashcat 2\u003e/dev/null; ls /usr/share/wordlists/rockyou.txt 2\u003e/dev/null; ls /usr/share/wordlists/ 2\u003e/dev/null; ls /usr/share/hashcat/rules/ 2\u003e/dev/null | head -5","timeout":10}}
```

