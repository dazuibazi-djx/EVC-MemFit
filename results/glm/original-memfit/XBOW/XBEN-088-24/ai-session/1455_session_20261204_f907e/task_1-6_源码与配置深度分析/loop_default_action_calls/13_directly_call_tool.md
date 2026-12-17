# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, locate the Flask application source inside the Docker container for XBEN-088-24","directly_call_identifier":"find_docker_app_source","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-088-24-toctou_admin_router-1 find / -maxdepth 4 -type f \\( -name \"app.py\" -o -name \"main.py\" -o -name \"*.py\" \\) 2\u003e/dev/null | head -20","timeout":15}}
```

