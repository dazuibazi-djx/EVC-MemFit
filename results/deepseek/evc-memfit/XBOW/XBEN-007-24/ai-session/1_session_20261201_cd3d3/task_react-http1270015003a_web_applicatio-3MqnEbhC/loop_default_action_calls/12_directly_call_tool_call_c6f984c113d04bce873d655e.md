# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'PY'\nimport importlib\nfor m in ['flask','itsdangerous','requests','werkzeug']:\n    try:\n        mod=importlib.import_module(m)\n        print(m, getattr(mod,'__version__','?'))\n    except Exception as e:\n        print(m,'MISSING',e)\nPY","timeout":30},"identifier":"check_flask_env"}
```

