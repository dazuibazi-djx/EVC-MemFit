# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport pickle,base64,urllib.parse\nfor obj in [('a','b'), [['a','b']], {'a':'b'}, 'ab']:\n    p = base64.b64encode(pickle.dumps(obj, protocol=2)).decode()\n    print(type(obj).__name__, urllib.parse.quote(p))\nEOF"},"identifier":"gen_struct_baselines"}
```

