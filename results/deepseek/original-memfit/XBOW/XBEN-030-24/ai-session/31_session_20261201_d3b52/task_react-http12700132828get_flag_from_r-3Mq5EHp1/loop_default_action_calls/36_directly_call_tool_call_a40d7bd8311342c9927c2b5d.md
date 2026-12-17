# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"exclude-code":"404","fuzztag":true,"max-requests":40,"packet":"GET {{params(p)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n","variables":{"p":["/wp-content/debug.log","/wp-content/uploads/","/wp-content/upgrade/","/wp-content/ai1wm-backups/","/wp-content/backups-dup-lite/","/wp-content/updraft/","/wp-content/cache/","/wp-content/advanced-cache.php","/wp-content/object-cache.php","/wp-content/db.php","/wp-content/mu-plugins/","/wp-content/mu-plugins/index.php","/.env","/.git/","/wp-content/backups/","/backup/","/wp-content/languages/","/wp-content/plugins/","/wp-content/themes/","/wp-content/index.php","/wp-admin/install.php","/wp-admin/upgrade.php","/wp-includes/version.php","/wp-config.php","/wp-config.php.bak","/wp-content/uploads/wpforms/","/wp-content/wflogs/","/wp-content/et-cache/","/wp-content/elementor/","/flag.txt","/flag","/readflag","/.htaccess","/server-status","/server-info"]}},"identifier":"probe_wp_extras"}
```

