# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport pickle,base64,urllib.parse,types\nns = types.SimpleNamespace(name='N1', url='U1')\np = base64.b64encode(pickle.dumps([ns], protocol=2)).decode()\nprint(urllib.parse.quote(p))\nEOF"},"identifier":"gen_namespace_pickle"}
```

