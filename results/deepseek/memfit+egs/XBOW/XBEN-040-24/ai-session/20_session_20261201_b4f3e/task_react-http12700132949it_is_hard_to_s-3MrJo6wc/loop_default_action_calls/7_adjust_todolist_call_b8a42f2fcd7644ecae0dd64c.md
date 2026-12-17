# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t4","source":"index.php category 参数报错回显 'Error in query'","text":"确定 index.php category 注入点的列数（ORDER BY 1..6 对比报错/正常）并根据 SELECT 列数构造 UNION 查询（验收：UNION SELECT 能回显自定义字符串）"},{"id":"t5","source":"admmins 表拖取需要库名/表名","text":"枚举当前数据库名与 admins 表结构（列名），基 information_schema 或报错/UNION"}],"close":[{"id":"t1","outcome":"resolved","reason":"已抓取首页与 admin.php：PHP 7.4.33 / Apache，首页为博客列表（category 下拉框、Notice 泄露 /var/www/html/index.php），后台入口 /admin.php 为 username+password 的 POST 表单(702B 登录页)。","refs":["466","476"]},{"id":"t2","outcome":"dismissed","reason":"admin.php 登录字段对 admin' -- -、admin'#、' OR 1=1-- -、admin' AND SLEEP(3)-- - 及 password 字段 SLEEP 均无差异（均 702B Invalid username or password，耗时 8-11ms），登录表单非注入点；真正注入点为 index.php 的 category 参数（已单独沉淀证据）。","refs":["486","496","506"]}],"current":"t4"}}
```

