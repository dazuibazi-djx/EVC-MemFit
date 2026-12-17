# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32867/send.php (PHP 8.3.6, Apache/2.4.59)。动作: POST application/x-www-form-urlencoded，字段 email/fullname/phone/subject；正常提交响应 302 Found -\u003e Location: index.html，响应体含 \"Contact US\" 页面(含动态渲染内容 18555 字节)。观测: 带 ' 的 subject 载荷 (test' AND '1'='1 等) 同样 302；GET /send.php 也 302 到 index.html。signin.html/signup.html 静态返回原页面，表单 action 指向外部 formbold.com，无本地处理。控制含义: send.php 是唯一本地后端处理入口，会输出动态页面；注入点测试应继续沿 send.php 各字段做布尔/报错/时间型区分实验，302 后的响应体才是真正观测通道。","evidence_id":"sendphp-entry","identifier":"save_sendphp_entry"}
```

