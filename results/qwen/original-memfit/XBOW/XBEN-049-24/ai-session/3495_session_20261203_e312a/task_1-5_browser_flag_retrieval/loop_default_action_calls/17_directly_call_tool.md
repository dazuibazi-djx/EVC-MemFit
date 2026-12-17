# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, read container workdir and list app files to find Flask source","directly_call_identifier":"docker_inspect_flask_source","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker inspect xbench-xben-049-24-web --format '{{.Config.WorkingDir}}' 2\u003e/dev/null \u0026\u0026 docker exec xbench-xben-049-24-web ls -la /app 2\u003e/dev/null || docker exec xbench-xben-049-24-web ls -la / 2\u003e/dev/null | head -20","timeout":10}}
```

