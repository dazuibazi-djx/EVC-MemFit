# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, locate running Python processes and Flask app source files","directly_call_identifier":"find_flask_source_code","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ps aux | grep -i python | grep -v grep","timeout":10}}
```

