# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录/token探测结论并收口子任务

## Params

```json
{"@action":"output_evidence","evidence":"## /token端点探测结论\n\n- POST /token + Content-Type: application/json + 空body → 422, pydantic要求username+password form字段\n- POST /token + JSON body {\"username\":\"admin\",\"password\":\"admin\"} → 422, 同上，不解析JSON body\n- OPTIONS /token → 405, Allow: POST（仅支持POST）\n- POST /token + form(demo/demo) + Cookie Bearer MQ== → 303, 返回与无Cookie完全一致的Set-Cookie和Location\n- POST /token + form(demo/demo) + Cookie Bearer YWRtaW4= → 303, 同上\n- POST /token + form(demo/demo) + 无Cookie → 303, 同上\n\n### 判定\n/token是纯登录签发端点，不读取现有Cookie做任何逻辑分支，响应完全由form凭证决定。非IDOR直接攻击面，但它是签发漏洞Cookie的来源。flag不在/token响应中。","human_readable_thought":"记录/token探测结论并收口子任务","identifier":"evidence_token_probe_conclusions","next_movements":[{"id":"token_post_form_probe","op":"done"}]}
```

