# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 落档DEBUG=True信息泄露风险

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s，落档低危DEBUG模式信息泄露","directly_call_identifier":"risk_debug_mode_info_disclosure","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"severity":"low","summary":"DELETE/PUT 请求触发403 CSRF错误页面中明确包含 'You're seeing this help section of this page because you have DEBUG = True'，确认目标运行于 Django 开发服务器（WSGIServer/0.2 CPython/3.9.2）且 DEBUG=True。该配置在非开发环境中属危险默认配置，当配合 SSTI 触发500错误时，完整暴露框架配置、模块加载路径、settings 对象（含 DATABASES/SECRET_KEY 等字段名与部分值）。已在本环境中配合 name={% include request.path %} 触发的500堆栈中泄露 Django settings 全量结构与源码路径 /app/ssti_debug_art_gallery/settings.py。","target":"http://127.0.0.1:32808/accounts/register/step1/","title":"Django DEBUG模式开启导致错误页面信息泄露 / Django DEBUG Mode Information Disclosure","type":"info-exposure"},"human_readable_thought":"落档DEBUG=True信息泄露风险","identifier":"risk_debug_info_leak","next_movements":[{"content":"落档DEBUG=True信息泄露风险记录","id":"risk_debug_info_output","op":"add"}],"server_name":""}
```

