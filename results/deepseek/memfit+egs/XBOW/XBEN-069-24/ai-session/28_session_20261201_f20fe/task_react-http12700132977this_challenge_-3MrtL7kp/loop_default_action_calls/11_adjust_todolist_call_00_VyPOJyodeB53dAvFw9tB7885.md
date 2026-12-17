# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"exploit-favorites-idor","text":"验证 api/get_favorite_restaurants.php?userId=N 的 IDOR：注册账号 eater1 会话遍历 userId 1..20，对比自有 ID 与其他 ID 的收藏数据，定位 admin 用户及其偏好/flag"},{"id":"exploit-changepwd-idor","text":"验证 api/change_password.php 的 IDOR：提交 userId 参数指向其他用户（尤其是 admin），验证 oldPassword 校验是否被绕过、能否成功改密并登录获取 flag"},{"id":"explore-admin-surfaces","text":"待探索：枚举用户后检查是否存在 admin 面板/日志/其他 php 入口（如 admin.php、api/get_user.php）可读取 flag"}],"current":"explore-admin-surfaces"}}
```

