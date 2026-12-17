# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"容器内查 apache 配置与真实后端","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps 2\u003e/dev/null | grep -iE '32881|router|xyz' ; cid=$(docker ps -q --filter 'publish=32881' 2\u003e/dev/null | head -1); echo \"cid=$cid\"; [ -n \"$cid\" ] \u0026\u0026 docker exec $cid sh -c 'ls /etc/apache2/mods-enabled/ | head; cat /etc/apache2/sites-enabled/*.conf 2\u003e/dev/null | head -40; cat /etc/apache2/ports.conf 2\u003e/dev/null; ss -tlnp 2\u003e/dev/null || netstat -tlnp 2\u003e/dev/null | head -15; ps aux | head -15'"},"identifier":"docker_container_probe"}
```

