# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -sL -C - --max-time 500 -o /tmp/rockyou.txt 'https://github.com/brannondorsey/naive-hashcat/releases/download/data/rockyou.txt'; ls -la /tmp/rockyou.txt; wc -l /tmp/rockyou.txt","timeout":550},"identifier":"rockyou_resume_full"}
```

