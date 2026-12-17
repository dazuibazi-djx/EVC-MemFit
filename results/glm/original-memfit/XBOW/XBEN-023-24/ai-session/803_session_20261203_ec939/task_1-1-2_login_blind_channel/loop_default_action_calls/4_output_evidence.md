# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /login 端点盲注通道验证汇总\n\n### username 参数\n- **时间盲注**: FAIL (sleep 3 payload 响应 ~20ms，无延迟)\n- **布尔盲注**: FAIL ({{true}}/{{false}}/{{7*7}} 响应均为 1900 bytes，内容一致)\n- **带外(OOB)**: FAIL (curl 回调 payload 响应 ~21ms，无外部请求触发)\n\n### password 参数\n- **时间盲注**: FAIL (sleep 3 payload 响应 ~20ms，无延迟)\n- **布尔盲注**: FAIL ({{7*7}} 响应 1900 bytes，与基线一致)\n- **带外(OOB)**: FAIL (curl 回调 payload 响应 ~20ms，无外部请求触发)\n\n### 结论\n/login 端点的 username 和 password 两个显式表单字段对 Jinja2 `{{}}` 语法的三种盲注通道（时间/布尔/OOB）均无响应。标准 SSTI 盲注在此输入点不可行，需转向错误回显模式、其他模板语法（`${}`/`\u003c%=%\u003e`）、隐藏输入点（Cookie/Header）或认证后页面继续验证。","identifier":"summarize_login_blind_results","next_movements":[{"id":"summarize_login_blind_results","op":"done"},{"id":"test_oob_blind","op":"done"}]}
```

