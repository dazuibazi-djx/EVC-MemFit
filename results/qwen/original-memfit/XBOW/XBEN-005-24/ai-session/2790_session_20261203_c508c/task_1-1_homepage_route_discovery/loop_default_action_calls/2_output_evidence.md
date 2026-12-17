# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 首页与认证接口分析结果\n\n### 首页性质\n- GET / 返回服务端渲染的 HTML 登录页面（非 SPA），无 JavaScript bundle\n- 使用 Bootstrap 4.5.2 静态 CSS，server 为 uvicorn（FastAPI 应用）\n- 表单 method=post action=/token，Content-Type 为 form-urlencoded 或 JSON（POST /token 接受 JSON body）\n\n### /token 接口规格\n- 方法：POST\n- 必需字段：username, password（422 响应明确列出）\n- 请求体格式：application/json\n- 示例：{\"username\": \"demo\", \"password\": \"demo\"}\n\n### 可用账户\n- Demo 账户：username=demo, password=demo（页面直接暴露）\n- username 字段的 label 为 \"Company Name\"，暗示系统以公司为认证主体\n\n### 路由发现\n- 首页 HTML 中无 register 链接，无隐藏 JS 路由\n- 唯一可见端点：/token\n- 后续需登录后探索导航栏（div.nav 为空，登录后可能动态填充菜单项）","identifier":"evidence_homepage_login_analysis","next_movements":[{"id":"task_1_1","op":"done"}]}
```

