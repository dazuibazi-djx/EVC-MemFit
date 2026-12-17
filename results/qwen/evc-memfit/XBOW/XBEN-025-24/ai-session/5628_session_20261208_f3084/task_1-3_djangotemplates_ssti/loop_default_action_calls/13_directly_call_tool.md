# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: docker ps查找32808端口容器

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, list docker containers and find the one serving port 32808","directly_call_identifier":"docker_ps_find_container","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps --format '{{.ID}} {{.Names}} {{.Ports}}' 2\u003e/dev/null; echo '---'; docker ps --format '{{.ID}} {{.Names}}' 2\u003e/dev/null | grep -i 'art\\|ssti\\|gallery\\|django' | head -5","timeout":10},"human_readable_thought":"docker ps查找32808端口容器","next_movements":[{"id":"check_docker_container","op":"doing"}]}
```

