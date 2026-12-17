# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看容器与服务进程，确认 32974 对应的组件与代理链","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"docker ps --format '{{.ID}} {{.Image}} {{.Ports}} {{.Names}}' 2\u003e\u00261 | head -20; echo ---; ps aux 2\u003e/dev/null | grep -Ei 'apache|httpd|gunicorn|flask|haproxy|squid|nginx' | grep -v grep | head -20","timeout":20},"identifier":"inspect_docker_processes"}
```

