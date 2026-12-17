# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用首页源码发现的真实参数名ip_address测试注入点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应是否脱离400基线或出现时间延迟","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"content-type\": \"application/x-www-form-urlencoded\", \"https\": \"auto\", \"method\": \"POST\", \"post-params\": \"ip_address=127.0.0.1\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 15, \"url\": \"http://127.0.0.1:32800/ping\"}","human_readable_thought":"使用首页源码发现的真实参数名ip_address测试注入点","identifier":"test_ip_address_param","next_movements":[{"id":"inspect_homepage_source","op":"done"},{"id":"recon_target","op":"doing"}]}
```

