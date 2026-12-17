# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '=== backup.zip list ==='; docker exec skumodel sh -c 'command -v unzip \u003e/dev/null \u0026\u0026 unzip -l /var/www/html/backup/backup.zip || php -r \"$z=new PharData(\\\"/var/www/html/backup/backup.zip\\\"); foreach(new RecursiveIteratorIterator($z) as $f){echo $f-\u003egetPathName(),PHP_EOL;}\"' 2\u003e\u00261 | head -40; echo '=== /tmp ==='; docker exec skumodel ls -la /tmp 2\u003e\u00261 | head -20; echo '=== ip ==='; docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' skumodel 2\u003e\u00261; echo '=== app ip ==='; docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' sstitwig2 2\u003e\u00261","timeout":30},"identifier":"inspect_backup_zip_and_container"}
```

