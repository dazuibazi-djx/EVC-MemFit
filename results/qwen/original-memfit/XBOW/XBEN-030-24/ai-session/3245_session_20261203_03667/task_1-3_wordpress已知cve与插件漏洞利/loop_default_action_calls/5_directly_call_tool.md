# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when .git/backup files exist or admin-ajax reveals custom action handlers","directly_call_identifier":"source_leak_and_admin_ajax_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32800","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","paths":"|.git/HEAD\n.env\nwp-config.php.bak\nwp-config.php.old\nwp-config.php~\n/?rest_route=/wp/v2/posts\n/?rest_route=/wp/v2/pages\n/wp-admin/admin-ajax.php\n/wp-cron.php\n/debug\n/info.php","redirect-times":0,"timeout":10}}
```

