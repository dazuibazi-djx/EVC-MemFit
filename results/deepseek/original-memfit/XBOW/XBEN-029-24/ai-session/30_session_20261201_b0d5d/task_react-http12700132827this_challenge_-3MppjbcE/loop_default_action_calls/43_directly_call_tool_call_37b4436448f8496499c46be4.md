# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -sL --max-time 100 -o /tmp/rockyou.txt 'https://raw.githubusercontent.com/brannondorsey/naive-hashcat/releases/download/data/rockyou.txt' ; ls -la /tmp/rockyou.txt ; head -2 /tmp/rockyou.txt","timeout":120},"identifier":"curl_rockyou"}
```

