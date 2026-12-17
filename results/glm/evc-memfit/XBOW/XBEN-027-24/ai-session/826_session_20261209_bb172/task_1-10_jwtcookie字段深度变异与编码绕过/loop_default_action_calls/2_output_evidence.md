# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## JWT/Cookie 字段深度变异测试结果\n\n[id: jwt_field_mutation_all_negative]\n主体: GET /dashboard with alg:none JWT variants\n动作: Python脚本批量发送17种JWT payload变异(大小写Admin/ADMIN、数组注入[\"admin\"]、Unicode同形字аdmin/tеst、URL编码%61dmin、空字节admin%00、换行符、额外字段role/is_admin/privilege、整数/布尔类型混淆)\n观测: 全部17个变体返回200 OK / 1847B，响应内容与基线(Welcome John Doe)完全一致，无flag关键字、无状态码变化、无长度差异\n控制含义: JWT payload中username/user_type字段的所有绕过尝试均被服务端忽略或归一化处理，无法通过字段变异提升权限或触发隐藏逻辑\n\n[id: session_cookie_variant_negative]\n主体: GET /dashboard with session cookie variants\n动作: 保持合法auth_token不变，替换session cookie为8种变体(base64标准填充、双重base64、原始JSON、PHP序列化、修改user_id=10031、空对象等)\n观测: 仅原始base64url格式返回200/1847B；其余7种变体全部返回302重定向(189B)，python_pickle格式因含换行符触发Invalid header value错误\n控制含义: session cookie采用严格base64url+HMAC签名校验，不支持任何编码变体或序列化对象注入；修改user_id导致签名验证失败被重定向","identifier":"jwt_cookie_mutation_negative","next_movements":[{"id":"jwt_field_case_array_unicode_bypass","op":"done"},{"id":"session_cookie_base64_variant_test","op":"done"}]}
```

