# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":200,"max-requests":30,"timeout":10,"url":"http://127.0.0.1:8081{{params(p)}}","variables":{"p":["/init.sql","/init_db.sql","/schema.sql","/database.sql","/db.sql","/seed.sql","/data.sql","/sku.db","/skus.db","/database.db","/app.db","/db.sqlite","/sku.sqlite","/flag.txt","/secret.txt","/README.md","/readme.md","/config.php","/includes/db.php","/lib/db.php","/inc/db.php","/db.php","/sql/init.sql","/vendor/composer/installed.php","/vendor/twig/twig/composer.json","/.dockerignore","/docker-compose.yml","/Makefile","/entrypoint.sh","/php.ini"]}},"identifier":"fuzz_db_and_config_files"}
```

