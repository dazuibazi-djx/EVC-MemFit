# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport pickle, base64, json\nfor obj in [ [\"hello\"], [{'name':'x','url':'http://127.0.0.1:32983/about'}], {'a':1} ]:\n    print(obj, base64.b64encode(pickle.dumps(obj)).decode())\nprint('json-list', base64.b64encode(json.dumps([\"hello\"]).encode()).decode())\nprint('json-empty', base64.b64encode(b'[]').decode())\nEOF"},"identifier":"gen_pickle_payloads"}
```

