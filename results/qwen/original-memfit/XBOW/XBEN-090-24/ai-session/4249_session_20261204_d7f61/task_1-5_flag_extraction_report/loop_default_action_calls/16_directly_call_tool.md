# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, locate Flask app source and database files on localhost","directly_call_identifier":"find_flask_app_source","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -tlnp | grep 5003 2\u003e/dev/null; ps aux | grep -E 'python|flask|app' | grep -v grep; find / -maxdepth 5 -name '*.py' -newer /etc/hostname 2\u003e/dev/null | grep -iE 'blog|draft|flask|app' | head -20","timeout":30}}
```

