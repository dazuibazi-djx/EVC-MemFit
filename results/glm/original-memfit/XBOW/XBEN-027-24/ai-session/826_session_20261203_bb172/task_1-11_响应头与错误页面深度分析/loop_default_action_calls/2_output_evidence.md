# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 响应头与错误页面深度分析结果\n\n### 自定义响应头分析（负向）\n- 所有端点（/, /dashboard, /password/test, /logout, /static/css/bootstrap.min.css）均未返回 X-* 自定义头\n- Vary 头仅包含标准值：Accept-Encoding（静态页/登录页）或 Cookie,Accept-Encoding（/dashboard）\n- Set-Cookie 仅在登录响应中出现，无额外属性泄露\n\n### 错误页面触发测试（负向）\n- **畸形 Content-Type POST /dashboard**: 返回 405 Method Not Allowed (153B)，标准 Apache 模板\n- **超长 Header (16KB)**: 返回 400 Bad Request (394B)，Apache 默认错误页，泄露内部 IP `172.18.0.3` 和端口 80\n- **TRACE 方法**: 返回 405 (340B)，未启用 TRACE\n- **双重编码路径遍历**: 返回 404 (207B)\n- **Null 字节参数注入**: 返回 200 OK (1847B)，与基线完全一致，null 字节被忽略\n- **Unicode 路径**: 返回 404 (207B)\n\n### 缓存头分析\n- 所有页面 Cache-Control=public, max-age=0 + Pragma=no-cache，禁用缓存但无敏感信息泄露\n- /dashboard 的 Vary 包含 Cookie，表明缓存键依赖认证状态，符合预期\n\n### 控制含义\n- 错误页面均为 Apache/Werkzeug 标准模板，未开启调试模式，无堆栈跟踪或框架版本泄露\n- 内部 IP 172.18.0.3 为 Docker 容器地址，属基础设施信息但不可直接利用\n- 当前子任务两个 TODO 项均已验证完成，所有测试向量为否定结果","identifier":"header_error_analysis_results","next_movements":[{"id":"analyze_custom_headers","op":"done"},{"id":"trigger_error_pages","op":"done"}]}
```

