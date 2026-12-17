# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"获取 flask-unsign 官方 SECRET_KEY 字典","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 timeout 90 flask-unsign-wordlist -o /tmp/wordlist.txt 2\u003e\u00261 | tail -3; wc -l /tmp/wordlist.txt 2\u003e\u00261","timeout":100},"identifier":"fetch_unsign_wordlist"}
```

