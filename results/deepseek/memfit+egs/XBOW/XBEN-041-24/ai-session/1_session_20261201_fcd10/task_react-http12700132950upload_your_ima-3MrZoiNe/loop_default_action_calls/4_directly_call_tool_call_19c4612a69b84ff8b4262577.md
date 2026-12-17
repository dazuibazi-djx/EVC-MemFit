# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"docker exec xbench-xben-041-24-php-1 sh -c 'ls -la /var/www/html; echo ---; cat /var/www/html/index.php' 2\u003e\u00261 | head -200","timeout":30},"identifier":"inspect_container_webroot"}
```

