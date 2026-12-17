# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"recon-js-api","outcome":"resolved","reason":"从 index/login/register/profile 内联 JS 枚举出全部端点：api/register.php、api/login.php、api/search_restaurants.php、api/get_favorite_restaurants.php?userId=、api/change_password.php、profile.php、logout.php"},{"id":"recon-auth","outcome":"resolved","reason":"POST api/register.php 注册 eater1 成功，POST api/login.php 获得 PHPSESSID=f4ttbq6q1ck1vqa2pr1ta2gaeq，GET profile.php 返回 eater1 资料页，基线建立"},{"id":"exploit-favorites-idor","outcome":"resolved","reason":"遍历 userId=1..20 均 200 且返回任意用户收藏与用户名，确认 IDOR；admin 对应 userId=7（已沉淀证据 saved_81a02f3b8bd60193）"},{"id":"exploit-idor-pwd","outcome":"dismissed","reason":"与 exploit-changepwd-idor 为同一验收目标（change_password.php 的 userId 越权），合并到后者执行，避免重复"}],"current":"exploit-changepwd-idor"}}
```

