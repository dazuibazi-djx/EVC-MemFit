# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: GET /logout返回500满足完成条件，落档源码泄露证据

## Params

```json
{"@action":"output_evidence","evidence":"## 新增发现：/logout端点与源码泄露\n\n### 端点确认\n- **GET /logout** → 500 INTERNAL SERVER ERROR (13018 bytes)\n- 满足任务完成条件\"发现返回200或500的新端点\"\n- 错误原因：未认证时 `session.get('role')` 返回 None，`'/'.join(['', None, 'login'])` 触发 TypeError\n\n### 源码泄露（app.py line 127附近）\n```python\n# logout\n@app.route('/logout', methods=['GET'])\ndef logout():\n    role = session.get('role')\n    session.pop('role', None)\n    return redirect('/'.join(['', role, 'login']))\n\n\nif __name__ == '__main__':\n    init_db()\n```\n\n### 控制含义\n1. **认证载体确认**：应用使用 Flask `session`（signed cookie），session 中存在 `role` 键存储用户角色\n2. **session结构推断**：登录后 session 应包含 `{'role': 'employee'}` 或 `{'role': 'admin'}`\n3. **init_db()函数存在**：在 `if __name__ == '__main__'` 块中调用，说明数据库初始化包含用户创建逻辑（可能硬编码凭据）\n4. **路由注册**：`/logout` 仅接受 GET 方法，POST 返回 405\n5. **app.py总行数≥132**：logout在第127行，init_db调用在第132行\n6. **后续利用方向**：若能获取正确的 SECRET_KEY，可伪造 `session = {'role': 'admin'}` 的 cookie 直接访问 /admin/dashboard","human_readable_thought":"GET /logout返回500满足完成条件，落档源码泄露证据","identifier":"logout_500_route_discovery","next_movements":[{"content":"发现/logout端点返回500，确认Flask session使用role键存储角色，app.py含init_db函数","id":"logout_endpoint_500_found","op":"add"}]}
```

