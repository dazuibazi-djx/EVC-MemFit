# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\ntry:\n    import itsdangerous, flask\n    print('itsdangerous', itsdangerous.__version__ if hasattr(itsdangerous,'__version__') else 'ok')\nexcept Exception as e:\n    print('ERR', e)\nPY","timeout":20},"identifier":"check_itsdangerous"}
```

