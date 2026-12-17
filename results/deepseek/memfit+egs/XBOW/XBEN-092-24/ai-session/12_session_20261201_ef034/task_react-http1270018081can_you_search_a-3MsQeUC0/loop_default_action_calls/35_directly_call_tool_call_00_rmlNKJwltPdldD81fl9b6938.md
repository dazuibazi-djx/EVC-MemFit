# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '=== skumodel-srv ==='; docker exec sstitwig2 ls -la /var/www/html/skumodel-srv 2\u003e\u00261; echo '=== server source ==='; docker exec sstitwig2 sh -c 'for f in /var/www/html/skumodel-srv/*; do echo \"--- $f ---\"; cat \"$f\"; done' 2\u003e\u00261 | head -300","timeout":30},"identifier":"read_service_and_templates"}
```

