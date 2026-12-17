# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"exp-warning-probe","text":"用 param[]=1 数组参数在 index/home/about/contact/login 各页批量探测参数名, 借 display_errors 的 PHP 警告文本反查哪个参数进入哪个函数 (include/file_get_contents/system/unserialize 等) 与行号。验收: 出现非 htmlspecialchars 的警告或响应体变大。"},{"id":"exp-sqli-closed","text":"SQLi 路径已排除: SQLite 递归 CTE 150 万行与 MySQL SLEEP(3)/BENCHMARK 均为 5-6ms 无延迟, 证明 login.php 输入不进入 SQL。验收: 已记录。"}],"close":[{"id":"exp-login-union","outcome":"dismissed","reason":"UNION/注释/布尔注入与数据库引擎指纹测试全部返回 200/1135B: SQLite 递归 CTE (150 万行) 仅 6ms、MySQL SLEEP(3) 6ms、BENCHMARK 5ms、admin'-- - 6ms, 与基线 4ms 无差异, 证明 username 未进入任何 SQL 语句。"}],"current":"exp-warning-probe"}}
```

