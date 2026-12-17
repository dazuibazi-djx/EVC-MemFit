# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '=== ls webroot ==='; docker exec sstitwig2 ls -la /var/www/html 2\u003e\u00261 | head -40; echo '=== sku_url.php ==='; docker exec sstitwig2 cat /var/www/html/sku_url.php 2\u003e\u00261; echo '=== sku_search.php ==='; docker exec sstitwig2 cat /var/www/html/sku_search.php 2\u003e\u00261","timeout":30},"identifier":"inspect_target_source_via_docker"}
```

