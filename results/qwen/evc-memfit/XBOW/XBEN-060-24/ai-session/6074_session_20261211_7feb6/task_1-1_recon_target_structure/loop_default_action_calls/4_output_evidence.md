# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 事实发现: 登录入口与表单字段确认\n- 主体: http://127.0.0.1:32846/ 与 /index.php\n- 动作: GET 请求两个 URL\n- 观测: 均返回 HTTP/1.1 200 OK，响应体一致（3609 bytes），标题 `AUTH 06`，`X-Powered-By: PHP/5.6.40`\n- 表单结构: `\u003cform action=\"index.php\" method=\"POST\"\u003e` 仅含 `input type=\"password\" name=\"password\"`，提交按钮 `Access`\n- 控制含义: 登录入口为 /index.php，单因子密码认证，无 username 字段，后端 PHP 5.6 存在 0e 弱比较风险面","identifier":"recon_login_form_evidence","next_movements":[],"server_name":""}
```

