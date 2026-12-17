# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport inspect\nfrom impacket.examples.secretsdump import RemoteOperations, NTDSHashes, SAMHashes, LSASecrets\nprint(\"RemoteOperations:\", [m for m in dir(RemoteOperations) if not m.startswith('_')], flush=True)\nprint(\"RO init:\", inspect.signature(RemoteOperations.__init__), flush=True)\nprint(\"NTDS init:\", inspect.signature(NTDSHashes.__init__), flush=True)\nPY","timeout":60},"identifier":"introspect_secretsdump_api"}
```

