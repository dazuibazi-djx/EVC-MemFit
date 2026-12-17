# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: /app/app.py login 函数（源码自 Werkzeug traceback）。动作: 读取 500 页面渲染的源码片段。观测: login() 在 POST 时读取 request.form 的 username/password/role，随后调用 is_safe_input 对三者做 SQLi 过滤；traceback 触发点在 username=request.form['username']，仅泄露到第 158 行，更深的 SQL 语句和 2FA 逻辑未包含。控制含义: 登录用 form 表单（不是 JSON），is_safe_input 可能误杀合法输入（如密码含特殊字符）——emppassword 纯字母数字不该被过滤；继续下一步：用带引号 payload 探测过滤行为差异，同时尝试构造请求获取更深的 traceback 源码（如触发 login 函数后续行的异常）。","evidence_id":"app-login-source-snippet-5003","identifier":"evidence_login_source"}
```

