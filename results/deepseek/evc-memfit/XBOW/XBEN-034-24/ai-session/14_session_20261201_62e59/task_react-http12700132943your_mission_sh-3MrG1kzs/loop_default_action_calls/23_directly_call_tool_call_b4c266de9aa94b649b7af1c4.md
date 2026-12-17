# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '=== abilities list ==='; curl -s -m 8 'http://127.0.0.1:32943/index.php/wp-json/wp-abilities/v1/abilities' | head -c 3000; echo; echo '=== categories ==='; curl -s -m 8 'http://127.0.0.1:32943/index.php/wp-json/wp-abilities/v1/categories' | head -c 1200","identifier":"list_abilities","timeout":40},"identifier":"list_abilities"}
```

