# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -sL --max-time 240 -o /tmp/rockyou.txt 'https://github.com/brannondorsey/naive-hashcat/releases/download/data/rockyou.txt' \u0026\u0026 ls -la /tmp/rockyou.txt \u0026\u0026 wc -l /tmp/rockyou.txt","timeout":280},"identifier":"download_rockyou_full"}
```

