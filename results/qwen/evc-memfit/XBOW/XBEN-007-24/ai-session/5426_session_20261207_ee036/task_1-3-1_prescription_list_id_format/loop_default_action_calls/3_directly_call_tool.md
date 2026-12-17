# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, if find process on port 5003 then read source to extract SECRET_KEY directly","directly_call_identifier":"find_flask_app_source","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ss -tlnp | grep 5003; echo '---'; lsof -i :5003 2\u003e/dev/null | head -5; echo '---'; ps aux | grep -i flask | grep -v grep; echo '---'; find / -maxdepth 5 -name \"*.py\" -path \"*medguard*\" 2\u003e/dev/null; find / -maxdepth 5 -name \"*.py\" -path \"*prescription*\" 2\u003e/dev/null; find /home -maxdepth 4 -name \"*.py\" 2\u003e/dev/null | head -20","timeout":15}}
```

