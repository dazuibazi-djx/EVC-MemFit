# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"admin md5 7d39307ae824e70052c0aa16816a9b16 经完整 rockyou (14,322,698 行) 全量爆破未命中；此前 10k 词表、常见盐变体、数字组合、规则组合也均未命中。数据库可能含非 rockyou 覆盖的自定义密码（如 PayBuddies 相关组合词），或 PHP 端使用 password_verify 而非 md5 比对。下一步：尝试自定义词表生成（paybuddies 组合词）+ 若仍失败，再检验密码校验函数（可注入构造 SELECT 返回已知 bcrypt $2y$ 哈希行验证 password_verify 假设）。","evidence_id":"hash_crack_progress","identifier":"update_crack_progress"}
```

