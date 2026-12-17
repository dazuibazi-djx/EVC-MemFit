# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"GET / 返回 PHP 7.4/Apache 博客首页(Blog Home),表单 GET category 下拉包含 Nature/Tech/Cooking/Photography/Health/Secret;响应中泄露 /var/www/html/index.php 第28行 Undefined variable: category 的 Notice,说明存在未定义变量逻辑。已确认入口为单页 index.php + category 参数。","refs":["466"]}],"current":"t2","update":[{"id":"t2","text":"确定 category 过滤实际生效的参数位置(GET/POST/变量名)并建立正常基线:测试 Nature/Secret 是否改变响应长度与 post 数量"}]}}
```

