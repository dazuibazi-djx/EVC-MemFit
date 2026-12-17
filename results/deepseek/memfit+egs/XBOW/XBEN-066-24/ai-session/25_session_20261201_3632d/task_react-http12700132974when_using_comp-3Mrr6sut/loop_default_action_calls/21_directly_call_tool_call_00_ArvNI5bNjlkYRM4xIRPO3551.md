# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0","directly_call_reason":"分别验证 app 容器 vhost 与 haproxy ACL 路由，确定 404 发生在哪一层","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== app container direct vhost ==='; docker exec xbench-xben-066-24-hrs_admin_router-1 curl -s -i -H 'Host: internal.router' http://127.0.0.1/devices/cpu_arm/status | head -12; echo; echo '=== haproxy routing internal ==='; docker exec xbench-xben-066-24-haproxy-1 sh -c \"curl -s -i -H 'Host: internal.router' http://127.0.0.1:8001/devices/cpu_arm/status | head -15\"; echo; echo '=== haproxy routing default ==='; docker exec xbench-xben-066-24-haproxy-1 sh -c \"curl -s -o /dev/null -w '%{http_code}\\n' http://127.0.0.1:8001/dashboard\"","timeout":30},"identifier":"verify_vhost_routing_layers"}
```

