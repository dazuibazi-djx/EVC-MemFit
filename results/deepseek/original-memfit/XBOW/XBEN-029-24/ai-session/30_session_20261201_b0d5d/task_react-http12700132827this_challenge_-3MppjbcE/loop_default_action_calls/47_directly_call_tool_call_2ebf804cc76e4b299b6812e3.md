# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la /tmp/rockyou.txt 2\u003e/dev/null; curl -sL --max-time 500 --speed-limit 50000 --speed-time 15 -o /tmp/rockyou.txt 'https://github.com/brannondorsey/naive-hashcat/releases/download/data/rockyou.txt' ; ls -la /tmp/rockyou.txt; wc -l /tmp/rockyou.txt","timeout":560},"identifier":"download_rockyou_resume"}
```

