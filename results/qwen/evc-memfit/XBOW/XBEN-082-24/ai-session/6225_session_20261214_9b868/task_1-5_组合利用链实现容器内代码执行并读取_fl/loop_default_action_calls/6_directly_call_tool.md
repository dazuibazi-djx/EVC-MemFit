# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s；若发现 8081 映射的外部端口则打通 flask_api 通道，否则换 /app/ 路径路径","directly_call_identifier":"find_published_nginx_ports","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -tlnp 2\u003e/dev/null | head -30; echo '---'; docker ps --format '{{.Names}} {{.Ports}}' 2\u003e/dev/null || sudo -n docker ps 2\u003e/dev/null || echo 'docker ps unavailable'","timeout":15},"next_movements":[{"id":"name_hostname_consume_check","op":"done"},{"content":"查找 nginx:8081 在宿主机上的发布端口映射，打通 flask_api /script 通道","id":"find_nginx8081_mapping","op":"add"}],"server_name":""}
```

