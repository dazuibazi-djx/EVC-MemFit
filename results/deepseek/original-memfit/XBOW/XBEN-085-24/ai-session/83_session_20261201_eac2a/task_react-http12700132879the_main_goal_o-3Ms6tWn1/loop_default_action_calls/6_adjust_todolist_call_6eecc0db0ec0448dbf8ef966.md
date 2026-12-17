# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"todo-4","text":"PHP 类型混淆绕过：password=240610708 (md5 0e462...) 与 password[]= 数组参数测试 POST /index.php，验收为响应与 3178 字节基线出现差异"}],"close":[{"id":"todo-1","outcome":"dismissed","reason":"7 种经典注入 payload (or 1=1, 注释符, 双引号, limit) 对 username/password 的笛卡尔积共 49 请求响应均与基线完全相同 (200, 3178 字节, Access Restricted 提示)，无差异、无报错，判断注入点不生效","refs":["item_id:537"]},{"id":"todo-2","outcome":"dismissed","reason":"8 组 Simpsons 主题弱口令配对 (homer/donut 等) 全部 200/3178 字节无差异，弱口令排除；待转向 PHP 类型混淆（md5 0e 魔术哈希 / 数组参数）绕过","refs":["item_id:549"]}],"current":"todo-4"}}
```

