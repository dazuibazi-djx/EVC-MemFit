# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录凭据变体全部失败的否定结论

## Params

```json
{"@action":"output_evidence","evidence":"## 密码处理逻辑逆向结论\n\n**测试覆盖**: 22种凭据组合全部失败，响应一致为 `\"Invalid credentials. If you are admin go to admin login\"`\n\n**已验证的测试维度**:\n- 明文密码: emp/emppassword, admin/admin, admin/password, admin/admin123, admin/emppassword\n- MD5哈希: md5(emppassword)=286785d7b626345e4d8eada5abb15d02\n- SHA256哈希: sha256(emppassword)=13206f240b374ba4e23414e2a02bbd89163b4b1a768c975460f72457547c0ea6\n- 用户名变体: Emp, EMP, employee, admin\n- 密码变体: emp, password, 123456, 空字符串\n- role变体: employee, admin, 空, EMPLOYEE, Employee\n- multipart/form-data编码: 同样失败\n\n**判定**:\n- `is_safe_input()`过滤通过（返回\"Invalid credentials\"非\"Invalid input\"），输入正常进入SQL查询\n- 所有组合在数据库中无匹配行，应用不区分\"用户不存在\"与\"密码错误\"\n- 提供的emp/emppassword凭据在当前认证逻辑下不可用\n\n**根因推测**: 服务端可能对密码做了特定哈希（如werkzeug.security.generate_password_hash）后与DB存储值比较，但实际DB中的密码哈希对应的是另一个原始密码值。或者username字段在DB中的实际值与\"emp\"不同。无RCE/SSTI/源码读取能力确认具体逻辑。\n\n**此路径封堵**: 经典凭据变体和哈希变体均无法建立有效会话。","human_readable_thought":"记录凭据变体全部失败的否定结论","identifier":"evidence_credential_exhaustion","next_movements":[{"content":"密码逻辑逆向完成：22种凭据变体全部失败，无有效会话建立路径，根因为DB中无匹配记录","id":"cred_logic_dead_end","op":"add"}],"server_name":""}
```

