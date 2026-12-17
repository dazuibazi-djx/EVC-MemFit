# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"a1","text":"注册普通账号：POST http://127.0.0.1:5003/register (username,password,confirm_password,submit)，抓取 Set-Cookie session。验收：响应含 Set-Cookie 或跳转登录页成功"},{"id":"a2","text":"登录并保持会话：POST /login 获取有效 session（含 _user_id），访问 /dashboard 确认已登录。验收：/dashboard 返回非登录页内容"},{"id":"a3","text":"访问自身草稿：以会话 GET /dashboard 与 /api/drafts，抓取草稿条目链接与 ID 形态(数字/自增/UUID)。验收：拿到含草稿 ID 的响应报文"},{"id":"a4","text":"创建一条自己的草稿（仅写入自己数据，不动他人），用于基线对照。验收：新建草稿有可见 ID"},{"id":"a5","text":"确定草稿详情接口 URL 形态（如 /draft/\u003cid\u003e 或 /api/drafts/\u003cid\u003e）并记录完整请求报文，作为越权基线。验收：自身草稿详情返回正文与 id 字段"},{"id":"a6","text":"保存认证与草稿基线证据（auth_cookie_obtained、own_draft_baseline）。验收：save_evidence 两条证据落库"}],"current":"a1"}}
```

