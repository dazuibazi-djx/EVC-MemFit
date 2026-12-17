# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, list all Python files in the Flask app directory to find the actual app source","directly_call_identifier":"list_flask_app_files_in_container","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-088-24-toctou_admin_router-1 find /var/www/toctou_admin_router -type f -name \"*.py\"","timeout":15}}
```

