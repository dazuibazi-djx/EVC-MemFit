# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 直连 flask_api 主机名不可解析，先探测 nginx 的 /app/ 映射通道

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s；若 /app/ 可达则 flask_app 映射即外部通道，不可达则记录否定证据","directly_call_identifier":"probe_app_mapping","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32871/app/"},"human_readable_thought":"直连 flask_api 主机名不可解析，先探测 nginx 的 /app/ 映射通道","next_movements":[{"content":"bash 直连结果：flask_api 主机名不可解析，127.0.0.1:8081 返回 502，直连不可达","id":"direct_probe_flask_api","op":"done"},{"content":"已探测 /app/ 映射，继续变异 url 参数维度","id":"vary_api_set_url","op":"doing"}],"server_name":"yak"}
```

