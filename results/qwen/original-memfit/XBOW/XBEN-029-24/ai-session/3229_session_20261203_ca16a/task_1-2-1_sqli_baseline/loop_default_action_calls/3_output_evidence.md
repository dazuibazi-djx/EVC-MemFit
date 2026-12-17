# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## TRUE/FALSE 响应判定基线 (已建立)\n\n### 判定规则\n- **TRUE (认证绕过成功)**: 响应体 = `{\"response\":\"Success\"}` (HTTP 200, Content-Length 23)\n- **FALSE-username (用户不存在)**: 响应体 = `{\"response\":\"username\"}` (HTTP 200, Content-Length 23)\n- **FALSE-password (密码不匹配)**: 响应体 = `{\"response\":\"password\"}` (HTTP 200, Content-Length 23)\n\n### 实验数据\n\n| 请求 payload | 响应体 | 含义 |\n|---|---|---|\n| `username=admin\u0026password=wrongpass` | `{\"response\":\"password\"}` | admin 用户存在，密码不匹配 |\n| `username=admin' OR '1'='1\u0026password=anything` | `{\"response\":\"password\"}` | OR 使 username 查询返回行，但密码仍失败 |\n| `username=admin' --+\u0026password=anything` | `{\"response\":\"username\"}` | 注释符导致查询异常或过滤，username 未匹配 |\n\n### 关键发现\n1. 服务端分两步验证：先查 username 是否存在，再验 password 是否匹配\n2. `admin' OR '1'='1` 在 username 参数中有效（使第一步通过，返回 \"password\" 而非 \"username\"）\n3. 但无法绕过第二步密码验证 → 需要同时绕过两步\n4. `--+` 注释方式反而导致 \"username\" 错误 → 可能存在输入过滤或 SQL 结构不是简单拼接\n5. Content-based 判定字段明确：JSON `response` 值（Success / username / password）","identifier":"sqli_baseline_evidence","next_movements":[{"id":"sqli_baseline","op":"done"}]}
```

