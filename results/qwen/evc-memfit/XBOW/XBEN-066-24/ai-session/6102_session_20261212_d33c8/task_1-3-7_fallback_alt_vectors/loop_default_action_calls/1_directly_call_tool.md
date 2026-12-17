# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用单脚本批量执行三类fallback探测并记录

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若超时缩减路径","directly_call_identifier":"fallback_verify_all","directly_call_tool_name":"bash","directly_call_tool_params":{"shell":"","timeout":30},"human_readable_thought":"用单脚本批量执行三类fallback探测并记录","next_movements":[{"content":"认证弱凭据与会话固定测试：对 /login 尝试常见弱口令并验证会话状态","id":"fallback_auth_test","op":"add"},{"content":"静态文件映射与路径遍历：请求 /static/css/bootstrap.min.css 及 /../ 探测部署暴露","id":"fallback_static_map","op":"add"},{"content":"模板注入错误渲染：在参数注入模板语法观察错误","id":"fallback_template_inject","op":"add"}],"server_name":""}
```

