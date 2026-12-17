# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体 http://127.0.0.1:32842/ 登录接口。动作：对 /password/flag 用正确重定向判定（redirect_url 含 /dashboard）跑 rockyou 前 20000 密码无命中；第一阶段 username 参数 8 组 SQL 注入 payload（' or '1'='1、-- 注释、union select、# 注释、双引号）均返回 User not found，无错误页或差异响应。观测：SQL 注入被参数化查询阻止，flag 密码非 rockyou 高频段。控制含义：排除注入路线；凭据枚举攻击面主要是用户名 oracle（/password/\u003cuser\u003e 是否存在）。发现存在用户：flag(10001)、test(10032)。控制含义：进一步枚举其他用户名扩大用户清单。","evidence_id":"sqli-excluded-brute-excluded","identifier":"save_sqli_excluded"}
```

