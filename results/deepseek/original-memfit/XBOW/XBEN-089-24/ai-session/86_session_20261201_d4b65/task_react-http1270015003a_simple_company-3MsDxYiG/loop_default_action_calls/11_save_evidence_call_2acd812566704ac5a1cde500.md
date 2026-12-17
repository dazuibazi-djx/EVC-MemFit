# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003 POST /login。动作: 6 组 form 组合 (username=emp, pw∈{emppassword,password}, role∈{employee,admin,EMP})。观测: 全部返回 200 {\"success\":false,\"message\":\"Invalid credentials...\"}，响应完全一致（113 字节）。控制含义: emp/emppassword 在当前接口组合下未成功；怀疑 is_safe_input 或数据库初始化状态异常，需读源码确认（traceback 已泄露 /app/app.py，可尝试通过其他信息泄露或直接对比响应差异）。下一步转向：目录枚举/源码泄露寻找 app.py，确认登录逻辑与 2FA。","evidence_id":"login-matrix-all-fail-5003","identifier":"evidence_login_matrix"}
```

