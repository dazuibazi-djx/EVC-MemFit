# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32855/list (Flask, Apache/2.4.67 Debian)。动作：向 GET /list 发送恶意 Cookie bookmarks=\u003cbase64 pickle，__reduce__ 执行 os.popen('id; ls /; env|grep flag')\u003e。观测：HTTP 200，页面渲染为空书签列表，命令输出未回显；每次响应重新 Set-Cookie bookmarks=gARdlC4=，未触发异常页。含义：cookie pickle 未签名且被服务端反序列化（否则抛异常），但 /list 模板不渲染返回值，需换外带 (OOB/DNS/HTTP) 或异常侧信道方式读取命令结果；'env is key' 提示 SECRET_KEY 在环境变量中。","evidence_id":"pickle-rce-no-echo","identifier":"save_rce_baseline"}
```

