# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32877/index.php。动作：将 data cookie 中序列化对象 O:11:\"UserProfile\" 的 userid 由 i:2 改为 i:1（其余不变，无签名校验）后重放 GET /index.php。观测：HTTP 200，页面以 userid=1 身份渲染笔记，返回 \"My Secret Flag flag{98494eec-b38e-4d5c-9541-0d1a49c173aa}\"。控制含义：确认客户端可篡改反序列化 cookie 导致水平越权，成功获取 flag。","evidence_id":"flag_obtained_idor","identifier":"evidence_flag"}
```

