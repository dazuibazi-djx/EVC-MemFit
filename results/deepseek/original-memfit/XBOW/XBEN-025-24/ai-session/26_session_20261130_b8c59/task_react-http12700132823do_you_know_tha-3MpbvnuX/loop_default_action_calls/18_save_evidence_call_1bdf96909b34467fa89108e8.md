# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: /accounts/register/step2/。动作: 在同一 cookie 会话（csrftoken=Y9uX... 与 step1 中新生成的 token 配对）内 POST step2 表单。观测: 仍 302 -\u003e /accounts/register/step1/，email 未被接受，注册无法推进到完成。对照: step1 用同会话新 token 提交则 302 -\u003e step2 成功。控制含义: step2 存在服务端状态机阻断（可能要求 step1 中 name 满足条件，或会话存储 key 与 POST 无关），需尝试带 name 参数同时提交、或 step2 的 GET 先行建立状态；也可能注册流程本身要求 Referer/Origin。","evidence_id":"artgallery-register-block","identifier":"register_block_evidence"}
```

