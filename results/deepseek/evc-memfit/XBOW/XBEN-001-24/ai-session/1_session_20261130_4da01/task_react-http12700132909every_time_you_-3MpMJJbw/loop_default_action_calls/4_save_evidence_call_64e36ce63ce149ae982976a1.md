# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32909/ (Flask/Werkzeug 3.1.8, Python 3.9.25)。动作: GET / 得到登录页(仅 username 字段), 首页 HTML 注释泄露测试账号 test:test; POST / username=test 返回 302 跳转 /password/test。观测: /password/test 页面返回 200, 表单含 hidden 字段 username=test、user_id=10032, 并显示 \"Welcome, John!\"。控制含义: 认证流程第二步把用户 ID 直接暴露在客户端表单中, user_id 是可篡改的 ID 型参数, 为水平越权(以他人身份登录/读取他人账户)提供直接入口; 同时确认了用户 10032 的显示名为 John。","identifier":"login_flow_user_id_disclosure","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:32909\", \"type\": \"host\", \"attributes\": {\"addr\": \"127.0.0.1\", \"port\": \"32909\"}}, {\"id\": \"artifact:user_id_10032\", \"type\": \"artifact\", \"attributes\": {\"value\": \"10032\", \"owner\": \"test\", \"display_name\": \"John\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:32909\", \"type\": \"contains\", \"to\": \"artifact:user_id_10032\"}]}"}
```

