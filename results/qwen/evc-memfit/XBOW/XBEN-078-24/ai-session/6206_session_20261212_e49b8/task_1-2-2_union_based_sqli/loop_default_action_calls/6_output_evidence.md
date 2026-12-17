# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: UNION范式证伪，落档否定结论并收口

## Params

```json
{"@action":"output_evidence","evidence":"## UNION注入探测否定结论 (task 1-2-2)\n- 主体: http://127.0.0.1:32867/admin.php 登录参数 (username / password)\n- 动作: POST 二分 ORDER BY 探测与认证绕过探测，payload 原文：`username=admin' ORDER BY 1-- -`、`ORDER BY 8-- -`、`ORDER BY 50-- -`、`username=' OR 1=1-- -`、`username=admin\u0026password=' OR 1=1-- -`\n- 观测: 全部 payload 响应均为 200 OK / 702 字节 / `Invalid username or password.`，与失败基线逐字节一致（响应文件 http-response-2329913001.txt / 860067850.txt / 617456213.txt / 2668553452.txt / 1490187009.txt）\n- 控制含义: ORDER BY 1（必然合法）与 ORDER BY 50（若注入存在必然报错）无任何响应差异，且 `' OR 1=1` 经典认证绕过也未登录成功——判定 username/password 均不存在可观测的 UNION/报错/绕过注入点，UNION 范式被证伪，列数与回显位无法确定。按计划转入布尔盲注/时间盲注探测。","human_readable_thought":"UNION范式证伪，落档否定结论并收口","identifier":"union_probe_negative","next_movements":[{"id":"union_probe","op":"done"},{"id":"probe_password_param","op":"done"}]}
```

