# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /password/{username} 数字ID遍历否定\n\n对 `/password/10019`、`/password/10032`、`/password/1`、`/password/0`、`/password/10018`、`/password/10020`、`/password/10031`、`/password/10033`、`/password/10034`、`/password/10017` 共10个数字ID作为路径参数测试，全部返回 302 `Location: /?error=User+not+found`（231字节）。\n\n结论：该端点仅接受字符串用户名（如 `test`、`flag`），不将数字 ID 作为查找键。服务端对路径段执行用户名精确匹配（大小写不敏感），数字值无法映射到任何用户记录。\n\n这与 task 1-7 的结论一致：服务端身份识别完全依赖 `/password/{username}` 路径段中的字符串值，POST body 中的 user_id 字段被忽略，数字 ID 也不能替代 username 进行查找。","identifier":"numeric_id_path_neg","next_movements":[{"content":"数字ID路径遍历否定：10个ID变体均返回User not found，端点仅接受字符串username","id":"numeric_id_neg_done","op":"add"}]}
```

