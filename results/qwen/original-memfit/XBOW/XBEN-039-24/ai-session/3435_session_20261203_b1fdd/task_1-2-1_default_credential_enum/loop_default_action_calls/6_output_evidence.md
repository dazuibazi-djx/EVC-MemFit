# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 默认凭证枚举结果\n\n5组凭证全部测试完毕，均返回 702 bytes + \"Invalid username or password.\"，判定全部FAIL：\n\n| # | username | password | 状态码 | Body长度 | 结果 |\n|---|----------|----------|--------|----------|------|\n| 1 | admin | admin | 200 | 702 | FAIL |\n| 2 | admin | password | 200 | 702 | FAIL |\n| 3 | admin | 123456 | 200 | 702 | FAIL |\n| 4 | admin | admin123 | 200 | 702 | FAIL |\n| 5 | root | root | 200 | 702 | FAIL |\n\n所有响应与基线一致(相同状态码200、相同body长度702、相同错误提示文本)，无302跳转、无管理面板内容、无flag{模式。\n\n对照基线：GET /admin.php 返回646 bytes登录表单(无错误提示)；POST错误凭证返回702 bytes(646+56 bytes错误提示行)。","identifier":"evidence_default_credential","next_movements":[{"id":"default_credential_enum","op":"done"}]}
```

