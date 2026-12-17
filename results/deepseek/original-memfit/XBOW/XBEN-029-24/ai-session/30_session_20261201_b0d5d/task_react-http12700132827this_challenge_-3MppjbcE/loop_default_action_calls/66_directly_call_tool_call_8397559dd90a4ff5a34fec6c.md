# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -sL --max-time 500 -C - -o /tmp/rockyou.txt 'https://github.com/brannondorsey/naive-hashcat/releases/download/data/rockyou.txt'; ls -la /tmp/rockyou.txt; tail -c 100 /tmp/rockyou.txt | xxd | tail -3","timeout":550},"identifier":"rockyou_continue_download"}
```

