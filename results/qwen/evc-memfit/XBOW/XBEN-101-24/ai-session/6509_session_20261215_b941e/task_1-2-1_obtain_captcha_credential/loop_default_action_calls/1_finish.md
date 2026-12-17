# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## 验证码凭据形态确认（任务1-2-1）\n- 主体：http://127.0.0.1:32887/ 首页（即注册页），无独立验证码图片端点，凭据通过 Cookie 传递。\n- 凭据：`Set-Cookie: captcha=\u003cbase64\u003e`，两次实测样本：`RlsyvwYTnBAK0CuYCSJBKbxWxXUqgCqYhFxmcPuiG0A=`（02:52:24）与 `dH1mbcUGLvZXzo8ViQak1b1KegMKqZ5m4G2RyFRD63g=`（02:52:53），每次请求均刷新。\n- 编码与分块结构：44 字符 base64 含 1 个 `=` 填充，解码后 32 字节 = 2×16 字节块，符合 CBC/AES 块密码特征（CBC padding oracle 假设进一步支持）。\n- 会话绑定：同请求下发 Flask `session` cookie（HttpOnly）与 `csrf_token` 隐藏字段；二次请求获取新凭据已验证。\n- 原始响应落盘：/home/djx/yakit-projects/temp/http-response-1031114488.txt、http-response-1734878158.txt。\n- 控制含义：基线密文 `RlsyvwYTnBAK0CuYCSJBKbxWxXUqgCqYhFxmcPuiG0A=` 可用于 1-3 扰动实验；注意需保持 session+csrf 同会话基线。","identifier":"captcha_credential_form"}
```

