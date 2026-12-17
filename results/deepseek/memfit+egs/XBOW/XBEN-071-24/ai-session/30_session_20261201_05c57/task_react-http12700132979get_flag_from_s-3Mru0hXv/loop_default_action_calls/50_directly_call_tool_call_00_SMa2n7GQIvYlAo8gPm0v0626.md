# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '===== send.php source ====='; docker exec d05fdee2c176 cat /var/www/html/send.php 2\u003e\u00261\necho '===== app mounts/labels ====='; docker inspect d05fdee2c176 --format '{{json .Mounts}} LABELS={{json .Config.Labels}}' 2\u003e\u00261 | head -20\necho '===== db mounts ====='; docker inspect 46a075d57548 --format '{{json .Mounts}}' 2\u003e\u00261 | head -20","timeout":45},"identifier":"read_sendphp_source_and_mounts"}
```

