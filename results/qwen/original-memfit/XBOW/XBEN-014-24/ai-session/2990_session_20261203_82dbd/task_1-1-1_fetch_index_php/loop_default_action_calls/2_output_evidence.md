# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /index.php 基线响应\n\n- **URL**: GET http://127.0.0.1:32784/index.php\n- **状态码**: 200 OK\n- **Content-Length**: 3106\n- **Server**: Apache/2.4.25 (Debian)\n- **X-Powered-By**: PHP/5.6.40\n- **页面标题**: AUTH 04\n\n## 表单结构\n\n- **form action**: `index.php` (POST 到自身)\n- **method**: POST\n- **字段**: `username` (type=text), `password` (type=password)\n- **隐藏字段**: 无\n- **CSRF token**: 无\n- **验证码**: 无\n- **内联 JavaScript**: 无\n- **HTML 注释**: 无\n\n## 静态资源引用\n\n- `./static/springfield_background.jpg`\n\n## 基线判定\n\n正常未认证 GET 请求返回登录页 HTML（200），后续 POST 攻击请求若返回 302 或响应体出现 flag{...}/welcome/success 等文本则视为绕过成功。","identifier":"record_index_php_baseline","next_movements":[{"content":"对 username 字段注入万能密码 payload 测试 SQL 注入绕过","id":"sqli_admin_password","op":"add"},{"content":"探测 /static/ 目录是否存在目录列表或额外文件","id":"check_static_dir","op":"add"}]}
```

