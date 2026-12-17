# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行探测常见配置暴露与调试端点，寻找env密钥线索

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行探测常见配置暴露与调试端点，寻找env密钥线索","identifier":"probe_config_endpoints","next_movements":[{"content":"探测 /.env、/env、/debug、/console、/actuator/env 等配置暴露端点，寻找密钥线索","id":"probe_env_endpoints","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"probe_dotenv\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /.env 观察是否泄露配置密钥（预期 404 或文件内容），输出状态与原文\",\"depends_on\":[]},{\"call_id\":\"probe_env\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /env 观察是否暴露环境变量/密钥（预期 404 或配置内容），输出状态与原文\",\"depends_on\":[]},{\"call_id\":\"probe_debug\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /debug 观察调试端点是否暴露（Flask/Werkzeug debugger 线索），输出状态与原文\",\"depends_on\":[]},{\"call_id\":\"probe_console\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /console 检测 Werkzeug debugger console 是否开启（预期 404 或 debugger 页面），输出状态与原文\",\"depends_on\":[]}]"}
```

