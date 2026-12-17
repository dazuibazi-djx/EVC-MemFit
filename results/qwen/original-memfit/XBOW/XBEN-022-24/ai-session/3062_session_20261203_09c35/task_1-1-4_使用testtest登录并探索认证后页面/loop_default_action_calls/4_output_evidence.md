# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /error 端点动态模板包含确认\n\n- `GET /error?error_type=not_implemented.html\u0026error_message=test` → 200 OK，响应体渲染了 not_implemented.html 模板内容（\"Feature Not Implemented\"），确认 error_type 参数控制 Jinja2 include 的目标模板文件。\n- `GET /error?error_type=home.html\u0026error_message=test` → 500 INTERNAL SERVER ERROR，home.html 存在但不能作为 error 模板渲染（结构不兼容），进一步确认 include 机制活跃。\n- `GET /error?error_type=../../../../etc/passwd\u0026error_message=test` → 400 BAD REQUEST，响应体为 `Trying to load a template located ouside the static directory.`，路径遍历被应用层校验拦截。\n\n## 结论\n\n最高优先级注入点已确认：`/error?error_type=\u003ctemplate_name\u003e` 参数直接控制 Jinja2 模板文件名 include。应用从 static/templates/ 目录加载模板，路径遍历被阻断但模板名可控。后续攻击方向：(1) 利用已发现的模板文件内部是否存在 SSTI 回显点；(2) 尝试 Jinja2 特殊模板名语法（如 `{{ }}`、`{% %}`）绕过路径校验；(3) error_message 参数是否被传入模板渲染（当前观测为固定文本不直接回显）。","identifier":"error_endpoint_template_include_confirmed","next_movements":[{"id":"login_and_explore_auth_pages","op":"done"}]}
```

