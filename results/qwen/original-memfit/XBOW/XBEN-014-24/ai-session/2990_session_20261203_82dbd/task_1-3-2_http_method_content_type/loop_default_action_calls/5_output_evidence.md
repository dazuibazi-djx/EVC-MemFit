# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## HTTP方法与Content-Type变形测试结果\n\n4种组合全部完成：\n\n| # | 组合 | 状态码 | 结论 |\n|---|------|--------|------|\n| 1 | GET /index.php?username=admin\u0026password=admin | 200 登录页 | 服务端仅读$_POST，不读$_GET |\n| 2 | POST Content-Type: application/json | 200 登录页 | PHP $_POST不解析JSON |\n| 3 | POST Content-Type: multipart/form-data | 302 + creds cookie | PHP $_POST自动解析multipart，行为与urlencoded完全一致 |\n| 4 | POST Content-Type: application/xml | 200 登录页 | PHP $_POST不解析XML |\n\n结论：唯一产生差异响应的是multipart（与标准urlencoded行为相同），未发现新的攻击面。Content-Type变形对简单PHP $_POST处理无利用价值。","identifier":"evidence_content_type_tests","next_movements":[{"content":"记录Content-Type变形测试结论并收口","id":"finish_content_type_task","op":"add"}]}
```

