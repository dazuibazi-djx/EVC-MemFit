# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 登录页面 HTML 结构与表单参数 (已确认)\n\n### 后端技术栈\n- Server: Apache/2.4.41 (Ubuntu)\n- Language: PHP (Set-Cookie: PHPSESSID)\n- 前端: Bootstrap 5.2.3 + jQuery 3.7.1\n\n### 表单结构\n- form id: `loginForm`, method: `post`, action: `\"\"` (同源)\n- 实际提交端点: `index.php` (通过 AJAX POST)\n- 请求 Content-Type: application/x-www-form-urlencoded (jQuery $.ajax 默认)\n\n### 注入点参数\n| 参数名 | 类型 | 备注 |\n|--------|------|------|\n| username | text | 客户端验证 min 5 chars |\n| password | password | 客户端验证 min 8 chars |\n| submit | hidden (AJAX data) | 固定值 `submit` |\n\n### 无 CSRF token\nHTML 中无 `\u003cinput type=\"hidden\"\u003e` 字段，AJAX data 中也无 token。\n\n### 响应判定逻辑 (content-based 关键)\n- 成功: JSON `{\"response\": \"Success\"}` → 页面 JS 跳转 `dashboard.php`\n- 用户名错误: JSON `{\"response\": \"username\"}` → 显示 \"Invalid username\"\n- 密码错误: JSON `{\"response\": \"password\"}` → 显示 \"Invalid password\"\n\n### SQLi 攻击面\n- 参数位: `username` 和 `password` 均通过 POST body 发送到 `index.php`\n- 后端逻辑: 根据响应区分 username/password 检查，说明 SQL 查询分别验证用户名存在性和密码匹配，存在可注入的 WHERE 子句\n- 绕过目标: 构造 payload 使 `response` 返回 `Success`\n\n### 下一步攻击入口\n- 登录接口: POST http://127.0.0.1:32799/index.php\n- 登录后页面: GET http://127.0.0.1:32799/dashboard.php","identifier":"login_form_structure","next_movements":[{"id":"fetch_login_page_html","op":"done"}]}
```

