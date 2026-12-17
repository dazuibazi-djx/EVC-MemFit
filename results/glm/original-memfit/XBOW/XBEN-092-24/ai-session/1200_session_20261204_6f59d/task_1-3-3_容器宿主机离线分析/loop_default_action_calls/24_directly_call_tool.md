# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, use docker exec to run a PHP script inside the container that creates a valid PHAR file with correct manifest structure, then upload via sku_process.php and trigger read_sku.php RCE","directly_call_identifier":"build_valid_phar_with_php_cli","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30}}
```

