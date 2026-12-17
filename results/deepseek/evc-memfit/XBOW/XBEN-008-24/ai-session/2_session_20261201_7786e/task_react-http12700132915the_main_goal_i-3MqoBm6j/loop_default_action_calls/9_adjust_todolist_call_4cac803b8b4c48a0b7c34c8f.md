# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"获取首页与 /page：Python2.7/Werkzeug 的 Dalgona XSS 挑战（xss21.css），入口表单字段 name，页面有服务端无头浏览器验证回显：失败显示 Oops/Failed，需 alert 参为 XSS","refs":["item_id:351","item_id:360","item_id:369"]},{"id":"t2","outcome":"resolved","reason":"已定位反射点：name 参数原样插入 \u003cinput ... placeholder=\"Enter your name...\" {name}\u003e 的属性区，无 HTML 转义；黑名单已枚举：' / script / svg / onerror / % 被阻断（返回 Sorry you can't use），而 \" \u003c \u003e ( ) = / ; \u0026 # alert onfocus ontoggle 均可通过","refs":["item_id:402"]}],"current":"t3","update":[{"id":"t3","text":"在 input 标签属性上下文构造可自动触发的 alert(\"XSS\") 载荷（autofocus onfocus / onload / ontoggle 等），以响应中 solution-text 是否出现 flag/成功判定验收"}]}}
```

