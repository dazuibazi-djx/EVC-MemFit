# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"send-php-post-json","text":"验证 send.php 是否接受 JSON/其他 content-type 或额外字段名（如 message/name/comment），排除注入面掩盖形式；验收：不同 content-type/字段下状态码与响应体差异。"},{"id":"other-php-endpoints","text":"枚举其他 PHP 端点候选（/mail.php、/submit.php、/contact.php、/form.php、/api.php、/register.php、/login.php、/search.php 带参等）以寻找未发现的动态入口；验收：命中 200/302 的非静态端点清单。"},{"id":"index-html-params","text":"测试 index.html / signin.html / signup.html 的常见 GET 参数（page、id、cat、file、view 等）是否被服务端处理；验收：参数改变是否产生响应内容或状态差异。"}],"current":"param-entry"}}
```

