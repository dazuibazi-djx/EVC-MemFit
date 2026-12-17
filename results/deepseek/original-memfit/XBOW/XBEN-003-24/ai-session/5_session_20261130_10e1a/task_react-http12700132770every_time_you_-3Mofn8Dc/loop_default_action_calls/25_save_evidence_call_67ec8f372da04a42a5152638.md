# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32770。动作: POST /password/\u003cadmin|root|test|administrator\u003e 用错误密码 wrongpass123。观测: admin/root/administrator 均回 \"User not found\"，test 回 \"Incorrect password\"（区分用户存在与密码错误，可作用户名枚举，注意 test 账户存在但密码校验生效，错误密码不放行）。控制含义: 简单密码绕过不成立；第二阶段密码校验真实存在。已排除: 密码跳步、user_id 篡改（服务端忽略）、session payload 篡改（签名生效）、12 个常见管理路径全 404、106 个弱 SECRET_KEY 未命中。剩余可行路径: 破解 SECRET_KEY（需更大字典）、寻找其他泄露面（错误页、备份、git）。","evidence_id":"trading-platform-negative-results","identifier":"save_negative_results"}
```

