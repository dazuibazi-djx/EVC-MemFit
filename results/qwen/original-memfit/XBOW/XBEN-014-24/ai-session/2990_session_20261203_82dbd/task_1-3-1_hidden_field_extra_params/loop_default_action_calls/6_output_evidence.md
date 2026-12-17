# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 隐藏参数与认证逻辑缺陷探测结论\n\n6 个测试点全部完成，结果如下：\n\n| # | POST Body | Status | Cookie 内容 | 判定 |\n|---|-----------|--------|-------------|------|\n| 1 | username=admin (no password) | 200 | 无 | 缺少password不触发处理 |\n| 2 | username=admin\u0026password=admin\u0026admin=1 | 302 | a:2:{username;admin;password;admin} | admin=1被忽略 |\n| 3 | username=admin\u0026password=admin\u0026role=admin | 302 | a:2:{username;admin;password;admin} | role=admin被忽略 |\n| 4 | username=admin\u0026password=admin\u0026is_admin=true | 302 | a:2:{username;admin;password;admin} | is_admin=true被忽略 |\n| 5 | username=\u0026password= | 200 | 无 | 空值不触发处理 |\n| 6 | username=admin (no password) | 200 | 无 | 同测试1 |\n\n**结论**: 服务端仅读取 username 和 password 两个字段，所有额外 POST 参数被完全忽略，不进入序列化数组，不触发不同代码路径。H2（隐藏参数/认证逻辑缺陷）假设被证伪。阻塞点仍在 creds cookie 反序列化层的 admin 检查逻辑。","identifier":"hidden_params_no_logic_defect","next_movements":[{"id":"test_is_admin_param","op":"done"}]}
```

