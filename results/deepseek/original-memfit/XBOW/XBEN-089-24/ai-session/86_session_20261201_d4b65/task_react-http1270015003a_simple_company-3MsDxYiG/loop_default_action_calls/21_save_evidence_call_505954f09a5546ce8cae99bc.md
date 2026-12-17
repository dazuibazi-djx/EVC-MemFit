# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003 POST /login 过滤器字符集。动作: 20 组 \"emp\"+单字符探测 (\\\\ % _ - ( ) , = \u003c \u003e ! @ # $ ^ \u0026 * + / ;)。观测: 仅 \"emp;\" 触发 Invalid input（71B），其余 19 组均到 SQL 层返回 Invalid credentials（113B）。控制含义: is_safe_input 黑名单至少包含 ' \" ;；其他符号放行。SQL 注入可行面：无引号 + 无分号（-- 注释、or、括号可用但当前似乎无数字型注入位；role/username/password 均字符串）。继续: 试 role/password 注入、布尔/时间盲注，以及 admin 凭据盲猜。","evidence_id":"filter-charset-blacklist-5003","identifier":"evidence_filter_charset"}
```

