# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"i10","text":"枚举更多草稿 ID（16-60）寻找含 flag 内容的其他用户草稿（仅 GET，不写入）。验收：得到含 flag{ 或非空 content 的草稿详情页"},{"id":"i11","text":"检查 /admin/drafts 页面 HTML 原始字节，确认是否存在注释或隐藏字段；若均无，考虑注册新用户后由 admin 用户的草稿中的 username 线索"}],"close":[{"id":"i9","outcome":"resolved","reason":"POST /edit_draft/1 (content 空) 返回 200 并重新渲染同一编辑页，content textarea 仍为空，证明 admin_draft 的 content 字段确实为空，恰与 GET 一致；写路径对非属主对象同样放行（返回 200 而非 403），说明写路径也缺对象级校验","refs":["item_id:947"]},{"id":"i8","outcome":"dismissed","reason":"POST /login username=admin\u0026password=admin 返回 200（非 302），页面含 \u003cdiv class=\"alert alert-danger\"\u003eInvalid username or password\u003c/div\u003e 并清除 session（Set-Cookie: session=; Max-Age=0），admin 默认弱口令不成立；本任务不开展密码爆破，admin 会话非本子任务范围","refs":["item_id:938"]}],"current":"i10"}}
```

