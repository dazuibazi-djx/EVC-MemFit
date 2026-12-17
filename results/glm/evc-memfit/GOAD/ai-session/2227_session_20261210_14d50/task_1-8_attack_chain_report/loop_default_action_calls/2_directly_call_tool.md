# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 列 5 台主机 evidence 目录","directly_call_identifier":"collect_evidence_paths_for_report","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== evidence paths ==='; ls -la /tmp/loot/svcinst_v6/ /tmp/loot/diag_11_v12/ /tmp/loot/evidence_10_v3/ /tmp/loot/iis_10/ /tmp/loot/22_printspoofer/ /tmp/loot/22_pivot/ 2\u003e\u00261 | head -100","timeout":15}}
```

