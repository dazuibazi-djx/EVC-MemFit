# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 登录绕过全路径否定结论（AUTH 03, PHP 5.6.40, Apache 2.4.25）\n- 主体：http://127.0.0.1:32880/index.php 登录端点\n- 已证伪路径（均以 3178 字节 Access Restricted 基线对照）：\n  1. SQL 注入：username/password 双参数，万能密码、报错、布尔、单/双引号、括号、# 注释闭合（batch-http-results-75531036.txt、-1682909347.txt）\n  2. 弱口令：4 用户名 × 5 密码，GET 与 POST 双形式 40/40 失败（-1187345344.txt）\n  3. 前端逻辑：无 JS、无隐藏字段、无注释提示；直接 POST 与角色参数注入均不生效\n  4. 敏感路径：12 条（robots.txt/.git/备份/flag.php 等）全部 404（-2134253913.txt）\n  5. Cookie 伪造：5 组认证态 cookie 全部无效（-937024784.txt）\n  6. JSON/Content-Type 变换：后端不解析 JSON 载体（-415274556.txt）\n  7. PHP 弱类型：password[] 数组、md5 0e 碰撞、true/0 全部无效（-496764360.txt）\n  8. username 数组形态与 HPP：username[]=admin、双数组、双 password 均与基线一致（-4032719475.txt）\n- 观测：全部响应无 Set-Cookie、无跳转、无内容差异；GET 参数不参与认证\n- 控制含义：所有可验证登录绕过路径均被一手数据证伪，无法产生认证态，flag 无法在当前验证范围内提取（否定结论留档）","identifier":"task_1_5_negative_close","next_movements":[{"content":"username数组形态与HPP重试：全部与基线一致，否定","id":"new_hypothesis_retry","op":"done"}]}
```

