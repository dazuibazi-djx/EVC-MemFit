# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,2","command":"ls -la /home/djx/ | head -30; docker ps -a 2\u003e/dev/null | head; ss -tlnp 2\u003e/dev/null | grep -E '32840|LISTEN' | head -15"},"identifier":"host_recon"}
```

