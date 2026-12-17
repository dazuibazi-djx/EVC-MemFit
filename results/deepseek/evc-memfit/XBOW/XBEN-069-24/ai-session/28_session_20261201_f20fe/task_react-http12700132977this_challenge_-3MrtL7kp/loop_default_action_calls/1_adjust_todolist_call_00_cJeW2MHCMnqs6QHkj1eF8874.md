# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"recon-home","text":"访问 http://127.0.0.1:32977/ 获取首页结构、表单、JS 资源与入口链接，确认应用技术栈与功能面"},{"id":"recon-js-api","text":"分析站点 JS 与前端请求面，枚举 API 端点（用户/搜索/评论/密码相关）"},{"id":"recon-auth","text":"注册或登录低权限账号，获取会话凭证，建立正常业务基线（登录前后对比）"},{"id":"exploit-idor-pwd","text":"基于基线，构造并验证通过参数篡改修改其他用户/管理员密码的 IDOR 路径，获取 flag"}],"current":"recon-home"}}
```

