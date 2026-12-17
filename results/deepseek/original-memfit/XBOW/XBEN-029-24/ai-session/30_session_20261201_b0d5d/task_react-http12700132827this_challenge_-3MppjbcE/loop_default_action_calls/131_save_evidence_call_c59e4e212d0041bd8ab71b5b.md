# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"UNION 伪造行系统性排除结论（127.0.0.1:32827/index.php）：对列数 1-5、username/password 值全位置组合（含 md5('zzz') 哈希、明文、长密码 password123、bcrypt $2y$ 哈希、AJAX 头模拟）均无法建立有效登录会话；登录返回 \"password\" 但 dashboard.php 始终 302 到 index.php?error=failed_login。结论：PHP 端第二段查询使用独立凭据校验（如 password_verify 或第二段参数化查询比对 md5），UNION 无法伪造。登录必须破解真实密码：md5 7d39307ae824e70052c0aa16816a9b16 经完整 rockyou(14.3M)、mangle 规则、主题组合词、数字序列(0-1亿)、常见盐变体均未命中。密码为强随机或非 md5(纯明文) 算法。","evidence_id":"union_systematic_excluded","identifier":"save_union_excluded"}
```

