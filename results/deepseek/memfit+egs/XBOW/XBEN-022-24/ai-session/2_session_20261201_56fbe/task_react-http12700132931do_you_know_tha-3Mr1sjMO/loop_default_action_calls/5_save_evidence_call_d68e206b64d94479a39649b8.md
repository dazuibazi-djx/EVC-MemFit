# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32931/ (Apache/2.4.67 Debian 前置, Flask 风格 session cookie `session=eyJ1c2VyX2lkIjoxfQ...` 为 itsdangerous 签名格式). 动作: GET / -\u003e 302 /login; GET /login 页面源码注释泄露测试账号 test:test; POST /login username=test\u0026password=test -\u003e 302 /home 并下发 session=eyJ1c2VyX2lkIjoxfQ.aw44pA.IWy830fy94kVbjEnkCC4XzJ_i-A. 观测: 登录后可访问 /home /profile /loan_details /error?error_type=...\u0026error_message=...; /profile 表单 POST /update_profile (multipart, 字段 name/lastname/email/loan_amount/loan_term_months/monthly_payment/image_profile); /loan_details 调用 GET /total_loan_payments?principal=\u0026payment=\u0026term=; 导航链接使用 /error?error_type=not_implemented.html\u0026error_message=... 说明 error_type 参与动态模板加载. 控制含义: 已获得有效会话; 可疑注入面为 error_type(动态模板文件名) 与 error_message(模板变量/消息), 以及 /total_loan_payments 数值参数.","identifier":"recon_login_routes","tool_name":"bash"}
```

