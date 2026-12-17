# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, success if Set-Cookie in 302 response contains flag value from os.getenv or printenv via eval","directly_call_identifier":"rce_exfil_add_setcookie_getenv","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15}}
```

