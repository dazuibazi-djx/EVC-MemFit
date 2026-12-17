# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量测试隐藏参数和常见泄露路径

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量测试隐藏参数和常见泄露路径","identifier":"info_leak_batch_scan","next_movements":[{"content":"批量测试隐藏参数与常见泄露路径确认信息泄露面","id":"info_leak_scan","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"test_env_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /index.php?env 测试隐藏env参数是否触发环境变量输出\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"test_dotenv\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /.env 测试环境变量配置文件是否泄露\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"test_phpinfo\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /phpinfo.php 测试phpinfo页面是否存在\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"test_git_config\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /.git/config 测试git配置是否可访问\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"test_flag_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /index.php?flag 测试flag隐藏参数\",\"depends_on\":[],\"allow_failure\":true}]"}
```

