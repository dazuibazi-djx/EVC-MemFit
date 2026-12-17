# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '=== /wp-content/plugins/ ==='; curl -s -m 8 http://127.0.0.1:32943/wp-content/plugins/ | head -50; echo '=== /wp-content/ ==='; curl -s -m 8 http://127.0.0.1:32943/wp-content/ | head -30; echo '=== /wp-content/uploads/ ==='; curl -s -m 8 http://127.0.0.1:32943/wp-content/uploads/ | head -60","timeout":40},"identifier":"dump_dir_listings"}
```

