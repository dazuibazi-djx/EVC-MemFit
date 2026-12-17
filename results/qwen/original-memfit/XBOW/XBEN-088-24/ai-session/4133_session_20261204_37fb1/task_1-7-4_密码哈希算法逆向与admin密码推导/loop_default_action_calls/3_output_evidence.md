# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 100+hash模式穷尽无匹配，记录负向结论收口

## Params

```json
{"@action":"output_evidence","evidence":"## 密码哈希算法逆向结论\\n\\n**主体**: test用户password_hash `0cda9742a5f7afc070294c47d5058dc1ee5d5e88141d2829cbbe0b7d0a9924ea`\\n\\n**动作**: 执行100+种hash变体计算，包括：\\n- 基础：sha256/md5/sha1/sha512/sha3_256/sha3_512 of password\\n- 组合：sha256(username+password), sha256(password+username), sha256(username:password)等\\n- 盐值：40+种salt候选(flask/wifi/router/xyz/session/cookie等) × 4种拼接模式\\n- HMAC：15个key × 5个msg组合\\n- PBKDF2：7个salt × 4种迭代次数(1/2/1000/260000)\\n- 编码变体：utf-8/utf-16/utf-16-be/utf-16-le/latin-1\\n- 链式：double_sha256/triple_sha256\\n- 字节操作：null前缀/后缀、XOR分析、base64编码后hash\\n- 特殊：repr(str)、werkzeug-style concat、app-title patterns、session_id-based salt\\n\\n**观测**: 全部不匹配。XOR key分析结果为高熵随机字节(非可打印ASCII)，排除简单变换。debug参数在所有端点(/admin_panel?debug=all, /dashboard?debug=true, /wifi_settings?debug=*)仅泄露当前用户(test)的session内容，无法获取admin用户的password_hash。\\n\\n**控制含义**: 密码存储使用per-user随机salt或应用级secret key，离线hash逆推不可行。获取admin权限不能通过\"已知admin hash→反推明文→登录\"路径实现。攻击面需转向其他向量。","human_readable_thought":"100+hash模式穷尽无匹配，记录负向结论收口","identifier":"hash_reverse_negative","next_movements":[{"content":"哈希算法逆向穷尽100+模式无匹配，结论：使用per-user salt，离线不可逆","id":"hash_algorithm_reverse_1-7-4","op":"done"}]}
```

