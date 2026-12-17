# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量请求源码备份与配置文件路径检测泄露

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应状态码与内容是否包含PHP源码或敏感配置","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"https":"auto","keyword":"\u003c?php","max-body-size":8192,"method":"GET","redirect-times":3,"regexp-match":"(?i)(\u003c\\?php|password|db_host|database|secret|flag|root)","timeout":10},"human_readable_thought":"批量请求源码备份与配置文件路径检测泄露","identifier":"index_backup_config_leak_check","next_movements":[{"id":"recon_target_page","op":"doing"}]}
```

