# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003 POST /login 的 is_safe_input 过滤器。动作: 6 组 username payload 对比 ('、' or 1=1--、emp'、emp\" 、admin、emp or 1=1)。观测: 含引号的 4 组返回 {\"message\":\"Invalid input\"}（71B），不含引号的 2 组返回 Invalid credentials（113B）——过滤器仅拦引号类字符，无引号注入不生效。控制含义: 登录逻辑区分\"过滤拦截\"和\"凭据错误\"，emp/emppassword 确实到达 SQL 查询但未命中；SQLi 需无引号绕过（数字/无引号上下文）或其他参数。尚未登录成功，todo-2 继续开放。","evidence_id":"sqli-filter-quote-block-5003","identifier":"evidence_sqli_filter"}
```

