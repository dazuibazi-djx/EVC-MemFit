# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec 26a384db0744 sh -c 'echo \"=== get.php ===\"; cat /var/www/html/wp-content/plugins/canto/includes/lib/get.php; echo \"=== download.php head ===\"; head -60 /var/www/html/wp-content/plugins/canto/includes/lib/download.php'","timeout":30},"identifier":"read_canto_get_php"}
```

