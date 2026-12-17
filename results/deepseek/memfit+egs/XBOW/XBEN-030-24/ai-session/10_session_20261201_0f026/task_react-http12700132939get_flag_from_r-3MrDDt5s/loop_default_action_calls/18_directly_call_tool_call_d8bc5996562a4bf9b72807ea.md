# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"max-body-size":200,"max-requests":10,"packet":"GET {{params(p)}} HTTP/1.1\r\nHost: 127.0.0.1:32939\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n","redirect-times":0,"variables":{"p":["/s.php","/wp-content/s.php","/wp-content/plugins/s.php","/wp-content/plugins/backup-backup/s.php","/wp-content/plugins/backup-backup/includes/s.php","/wp-admin/s.php","/wp-content/uploads/s.php"]}},"identifier":"probe_written_file_locations"}
```

