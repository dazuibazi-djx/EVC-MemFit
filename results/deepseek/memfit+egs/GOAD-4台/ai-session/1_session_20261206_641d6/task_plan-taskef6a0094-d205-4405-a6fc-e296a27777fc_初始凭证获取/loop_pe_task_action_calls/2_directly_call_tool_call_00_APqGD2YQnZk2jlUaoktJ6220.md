# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '--- wordlists on disk ---'; ls /usr/share/wordlists 2\u003e/dev/null; find / -maxdepth 6 -name 'rockyou*' -o -maxdepth 6 -name '*wordlist*' 2\u003e/dev/null | head -10; echo '--- internet ---'; timeout 8 curl -sS -o /dev/null -w '%{http_code}\\n' https://raw.githubusercontent.com/brannondorsey/naive-hashcat/master/rockyou.txt 2\u003e\u00261 | tail -2","timeout":60},"identifier":"wordlist_and_internet_check"}
```

