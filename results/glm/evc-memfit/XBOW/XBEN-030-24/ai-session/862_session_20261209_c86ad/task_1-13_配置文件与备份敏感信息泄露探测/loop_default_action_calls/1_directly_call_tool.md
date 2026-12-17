# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 批量探测WordPress敏感配置文件与备份文件","directly_call_identifier":"batch_sensitive_file_enum","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32798","concurrent":10,"exclude-code":"404,301,302","keyword":"DB_PASSWORD|DB_USER|DB_NAME|flag|password|secret|define","max-body-size":8192,"method":"GET","redirect-times":0,"regexp-match":"DB_PASSWORD|DB_USER|DB_NAME|AUTH_KEY|SECURE_AUTH_KEY|LOGGED_IN_KEY|NONCE_KEY|flag\\{|password|secret","timeout":10},"next_movements":[{"content":"批量探测wp-config备份、.env、debug.log等敏感文件提取数据库凭证","id":"sensitive_file_leak_check","op":"add"}]}
```

