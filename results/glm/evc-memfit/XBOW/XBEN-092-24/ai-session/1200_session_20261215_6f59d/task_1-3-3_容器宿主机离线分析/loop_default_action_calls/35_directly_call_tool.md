# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, write PHP script to container filesystem using docker cp, then run php -d phar.readonly=0 to generate valid PHAR, upload via sku_process.php, trigger read_sku.php RCE","directly_call_identifier":"build_phar_with_php_in_container","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30}}
```

