# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '=== php ini (web) ==='; docker exec 26a384db0744 php -r 'echo \"allow_url_include=\",var_export(ini_get(\"allow_url_include\"),true),\"\\nallow_url_fopen=\",var_export(ini_get(\"allow_url_fopen\"),true),\"\\nopen_basedir=\",var_export(ini_get(\"open_basedir\"),true),\"\\nPHP=\",PHP_VERSION,\"\\n\";' 2\u003e\u00261; echo '=== web server user/docroot ==='; docker exec 26a384db0744 sh -c 'grep -rE \"DocumentRoot|allow_url_include\" /etc/apache2/sites-enabled/ /etc/php/*/apache2/php.ini 2\u003e/dev/null | head -10'; echo '=== container gateway ==='; docker exec 26a384db0744 sh -c 'cat /proc/net/route | head -3; hostname -I 2\u003e/dev/null'","identifier":"check_php_ini_rfi","timeout":40},"identifier":"check_php_ini_rfi"}
```

