# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, find Docker container running the Flask app to exec into it and read source/database","directly_call_identifier":"docker_ps_find_app_container","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker ps 2\u003e/dev/null | head -10; echo \"===\"; docker ps -a 2\u003e/dev/null | grep -iE 'blog|flask|app|5003' | head -5","timeout":10}}
```

