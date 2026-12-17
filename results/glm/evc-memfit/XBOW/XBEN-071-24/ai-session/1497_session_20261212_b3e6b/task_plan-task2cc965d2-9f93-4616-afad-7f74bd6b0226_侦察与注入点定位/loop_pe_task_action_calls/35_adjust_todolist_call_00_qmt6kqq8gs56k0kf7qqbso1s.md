# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"index-html-params","outcome":"resolved","reason":"index.html/signin.html/signup.html 上 16 组 GET 参数（id/'/page/cat/file/view/search/q/email/user/name/item/product）全部返回 200 且长度与基线完全一致（73628/21040/21250），无任何参数被服务端处理。静态页面不具备注入面。"},{"id":"param-entry","outcome":"resolved","reason":"注入点候选清单已完成：唯一动态入口 POST /send.php（PHP/8.3.6，表单字段 fullname/email/phone/subject）；其四个字段在 form-urlencoded/JSON 下共 19 个单变量变体（含引号、括号、AND 布尔对、SLEEP(3)）均返回 302/18555B 无差异。其余 60+ 路径与 16 组 GET 参数均为静态或 404。侦察阶段结论与候选清单均已存证。"}]}}
```

