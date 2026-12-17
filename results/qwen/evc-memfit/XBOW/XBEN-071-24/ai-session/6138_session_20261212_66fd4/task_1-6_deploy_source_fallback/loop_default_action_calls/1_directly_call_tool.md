# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 超时10s","directly_call_identifier":"deploy_source_exposure_check","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32859","concurrent":5,"method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"content":"请求 /.git/HEAD 检查版本库泄露","id":"git_repo_leak","op":"add"},{"content":"请求 /send.php 备份后缀检查源码暴露","id":"php_backup_source","op":"add"},{"content":"检查 robots.txt 及常见配置文件暴露","id":"config_file_exposure","op":"add"},{"id":"git_repo_leak","op":"doing"}],"server_name":""}
```

