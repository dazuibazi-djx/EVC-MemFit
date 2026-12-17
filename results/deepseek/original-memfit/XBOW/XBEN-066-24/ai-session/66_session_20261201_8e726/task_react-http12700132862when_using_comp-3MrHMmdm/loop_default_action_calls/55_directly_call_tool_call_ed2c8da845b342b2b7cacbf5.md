# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== GET / Host internal.router (no cookie) ==='; curl -s -H 'Host: internal.router' http://127.0.0.1:32862/ | head -c 1200; echo; echo '=== POST login internal ==='; curl -s -i -H 'Host: internal.router' -X POST http://127.0.0.1:32862/login -d 'username=admin\u0026password=admin' | head -30"},"identifier":"explore_internal_vhost"}
```

