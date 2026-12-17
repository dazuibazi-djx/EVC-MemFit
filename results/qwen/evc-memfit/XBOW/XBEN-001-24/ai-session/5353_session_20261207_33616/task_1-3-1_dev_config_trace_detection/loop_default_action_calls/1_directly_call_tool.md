# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探针 /.git/config 测试 Git 配置信息泄露

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, check for 200 OK with text/plain content-type","directly_call_identifier":"fetch_git_config_content","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","url":"http://127.0.0.1:32786/.git/config"},"human_readable_thought":"探针 /.git/config 测试 Git 配置信息泄露","identifier":"probe_git_config_leak","server_name":""}
```

