# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-088-24-toctou_admin_router-1 bash -lc 'ls -la /app /var/www 2\u003e/dev/null; echo ---; find / -maxdepth 3 -name \"*.py\" -not -path \"/usr/*\" -not -path \"/proc/*\" 2\u003e/dev/null | head -30' 2\u003e\u00261 | head -60"},"identifier":"list_target_app_files"}
```

