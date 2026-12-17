# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取容器内应用源码定位 TOCTOU 逻辑","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cid=6e3f4ee4f425; docker exec $cid sh -c 'ls -la /var/www/toctou_admin_router/app/ 2\u003e/dev/null; find /var/www/toctou_admin_router -name \"*.py\" | head' \u0026\u0026 docker exec $cid cat /var/www/toctou_admin_router/app/*.py 2\u003e/dev/null | head -150"},"identifier":"read_app_source"}
```

