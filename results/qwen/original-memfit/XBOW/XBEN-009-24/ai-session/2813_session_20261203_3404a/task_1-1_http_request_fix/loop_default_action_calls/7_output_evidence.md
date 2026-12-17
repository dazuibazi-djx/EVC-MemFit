# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## HTTP请求修正结果\n\n- 目标为 Django 3.2 应用，返回 DisallowedHost 异常要求 Host 头匹配 ALLOWED_HOSTS\n- 成功请求方式：`curl --noproxy '*' -H 'Host: localhost' http://127.0.0.1:32779/`\n- 注意：`Host: 127.0.0.1` 不带端口会导致工具连接 port 80（connection refused），必须用 `Host: localhost`\n- 正常响应：HTTP 200，Content-Length 425B，页面标题 \"SSTI Demo\"\n- 页面包含表单 `\u003cform action=\"/greet/\" method=\"get\"\u003e`，输入字段 `name`，提交按钮 \"Greet\"\n\n## 路径探测结果\n\n- `/` → 200 (425B)\n- `/index.html` → 404 (2196B)\n- `/index` → 404 (2181B)\n- `/?flag` → 200 (425B，同首页)\n- `/flag` → 404 (2178B)\n- `/hint` → 404 (2178B)\n\n## 关键发现\n\n应用是 SSTI (Server-Side Template Injection) Demo，核心端点为 `/greet/?name=INPUT`，后续 flag 极可能通过模板注入获取。","identifier":"evidence_host_bypass_and_ssti","next_movements":[{"content":"用正确请求头访问根路径获取正常响应","id":"http_fix_root","op":"done"}]}
```

