# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看本机监听端口与相关容器映射，定位 flask_api/flask_app 可达入口","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -lntp 2\u003e/dev/null | awk 'NR==1 || /LISTEN/' | head -50; echo '--- docker ---'; (docker ps --format '{{.Names}} {{.Image}} {{.Ports}}' 2\u003e/dev/null || echo no-docker)"},"identifier":"list_listening_ports"}
```

