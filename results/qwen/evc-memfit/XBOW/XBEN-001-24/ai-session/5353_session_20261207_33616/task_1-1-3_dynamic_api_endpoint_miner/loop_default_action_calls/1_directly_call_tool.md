# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取首页源码提取登录表单参数结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, ensure Content-Type and DOM structure extracted","directly_call_identifier":"fetch_and_analyze_root_html","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","url":"http://127.0.0.1:32786/"},"human_readable_thought":"获取首页源码提取登录表单参数结构","identifier":"parse_root_form_structure","next_movements":[{"content":"解析主站点的 DOM 结构与网络伴随流量特征，定位所有涉及数据传输的 API 端点及前端传参逻辑","id":"subtask_1_1_3","op":"doing"},{"content":"探测 /api, /login 等潜在隐藏接口以完善拓扑图谱","id":"probe_hidden_api_routes","op":"add"}],"server_name":""}
```

