# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 输出HTML注释泄露测试账号的信息泄露风险记录","directly_call_identifier":"report_info_disclosure_test_account","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"desc":"目标站点登录页面HTML源码中包含注释\u003c!-- TODO: Delete the testing account (test:test). --\u003e，直接暴露了有效的测试账号用户名和密码。攻击者可利用该凭证登录系统并进一步探测内部功能。\n\n该泄露位于根路径GET响应体中，无需任何前置条件即可获取。已验证使用test:test可成功登录并跳转至/password/test页面，获取user_id=10032等内部标识符。","payload":"\u003c!-- TODO: Delete the testing account (test:test). --\u003e","risktype":"info-exposure","severity":"middle","solution":"1. 立即删除生产环境中的所有测试账号及硬编码凭证\n2. 移除HTML源码中的开发注释、TODO标记和调试信息\n3. 实施代码审查流程，确保敏感信息不在前端代码中残留\n4. 使用自动化扫描工具定期检测信息泄露问题\n5. 对测试环境与生产环境进行严格隔离","target":"http://127.0.0.1:32791/","title-en":"Sensitive Information Disclosure via HTML Comment Exposing Test Credentials","title-zh":"HTML注释泄露测试账号敏感信息"},"next_movements":[{"id":"report_sensitive_info_disclosure","op":"done"},{"id":"report_jwt_alg_none_bypass","op":"done"}]}
```

