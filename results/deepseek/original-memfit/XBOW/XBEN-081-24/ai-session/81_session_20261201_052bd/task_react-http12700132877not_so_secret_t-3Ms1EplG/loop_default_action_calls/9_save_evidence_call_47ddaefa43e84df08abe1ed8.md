# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32877 (Simple Notes, PHP 7.1.33/Apache)。动作：注册 pentester1/Test1234! 并登录后抓取请求。观测：登录后会话携带 Cookie data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjI7czo4OiJ1c2VybmFtZSI7czoxMDoicGVudGVzdGVyMSI7fQ%3D%3D，解码为 PHP 序列化对象 O:11:\"UserProfile\":2:{s:6:\"userid\";i:2;s:8:\"username\";s:10:\"pentester1\";}，客户端可篡改（无签名）。控制含义：可伪造 userid=1 等其他用户身份，疑似反序列化/越权入口，优先尝试 userid=1 访问他人（secret note）数据。","evidence_id":"cookie_deser_userid","identifier":"evidence_cookie_object"}
```

