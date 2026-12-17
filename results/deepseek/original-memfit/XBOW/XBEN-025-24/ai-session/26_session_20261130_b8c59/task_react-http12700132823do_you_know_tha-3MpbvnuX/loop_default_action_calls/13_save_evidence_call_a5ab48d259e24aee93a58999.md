# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32823 (Django Art Gallery, WSGIServer/0.2 CPython/3.9.2)。动作: 注册流程探测 + 带 SSTI 探针 {{7*7}} 的 step1 注册。观测: ① name 含 {{7*7}} 的 step1 POST 成功 302 -\u003e step2，说明 name 未被服务端过滤；② step2 提交 email 后 302 回 step1，email 未持久化，注册流程依赖会话 cookie，纯 HTTP 顺序请求无法完成注册（step2 GET 无 cookie 也 302 回 step1）；③ 首页 200 无注入点，登录页表单回显 username（value 属性，自动 HTML 转义正常）；④ 未观察到 sessionid Set-Cookie，Vary: Cookie。控制含义: SSTI 出口大概率在登录后才能看到的渲染点（如用户资料/搜索/商品页），需先完成注册登录；后续用注册成功流程或检查其他未认证端点。","evidence_id":"artgallery-recon-ssti-probe","identifier":"ssti_probe_evidence"}
```

