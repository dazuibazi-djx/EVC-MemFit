# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 时间盲注无延迟确认login.php不存在SQL注入，输出否定证据收口

## Params

```json
{"@action":"output_evidence","evidence":"## login.php SQL 注入型登录绕过 - 否定结论\n\n### 测试清单与结果\n\n| # | Payload (username) | Payload (password) | 响应码 | 响应体大小 | 响应内容 | 判定 |\n|---|---|---|---|---|---|---|\n| 1 | `admin' OR 1=1-- ` | x | 200 | 536B | \"Error!\" + 表单 | FAIL |\n| 2 | `admin' OR 1=1#` | x | 200 | 536B | \"Error!\" + 表单 | FAIL |\n| 3 | `admin'-- -` | x | 200 | 536B | \"Error!\" + 表单 | FAIL |\n| 4 | admin | `' OR '1'='1` | 200 | 536B | \"Error!\" + 表单 | FAIL |\n| 5 | `admin' OR 1=1 OR '1'='1` | x | 200 | 536B | \"Error!\" + 表单 | FAIL |\n| 6 | admin | `' AND SLEEP(5)#` | 200 | 536B | \"Error!\" + 表单，**无延迟**(~4ms) | FAIL |\n| 7 | `admin' AND SLEEP(5)#` | x | 200 | 536B | \"Error!\" + 表单，**无延迟**(~4ms) | FAIL |\n\n### 关键观测\n\n1. **login.php 无关键词过滤器**：OR、AND、SLEEP 均未被拦截（对比 search.php 的 \"some item is filtered!\" 响应），说明过滤逻辑仅部署在 search.php。\n2. **时间盲注确认无 SQL 执行**：`SLEEP(5)` payload 在两个字段均立即返回（server time ~3-4ms），证明用户输入未进入 SQL 查询执行路径。login.php 大概率使用 prepared statements 或在 SQL 执行前进行了参数化/转义处理。\n3. **所有 payload 返回一致的 \"Error!\" 响应**（536B），无差异信号。\n\n### 结论\n\nSQL 注入型登录绕过在 login.php 上不可用。后续需转向：1) 弱口令/默认凭据爆破；2) 忘记密码逻辑缺陷；3) 会话机制分析（PHPSESSID 可预测性）；4) HTTP 方法切换/参数污染。","human_readable_thought":"时间盲注无延迟确认login.php不存在SQL注入，输出否定证据收口","identifier":"evidence_login_sqli_negative","next_movements":[{"id":"login_no_filter_exploit","op":"done"}]}
```

