# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"cybersecurity-risk target=http://127.0.0.1:33068/login title=\"HTTP Request Smuggling (CL.TE)\" type=http-request-smuggling severity=high","evidence_content":"主体: 当前运行风险库（database_id=current）中 http://127.0.0.1:33068/login 的走私风险记录。动作: cybersecurity-risk 工具提交（本 scope 重新落档）。观测: 返回 JSON {\"operation\":\"save_risk\",\"operation_status\":\"completed\",\"risk_hash\":\"fac70a9fb531dbe9d8d11c11d97795a6\"}，工具输出行为 `[risk][HIGH] HTTP Request Smuggling (CL.TE) | URL: 127.0.0.1:33068/login | Type: http-request-smuggling`。风险内容含完整原始请求 POST /login + Host: 127.0.0.1:33068 + Content-Length: 4 + Transfer-Encoding: chunked + body `1\\r\\nZ\\r\\nQ`、9005ms i/o timeout 传输错误、三组对照（CL:27 对齐 302/178ms、CL-only 172ms/302、TE-only 193ms/302、GET 17ms/200）、五层架构指纹与五条修复建议。控制含义: 证明 CL.TE 请求走私风险已正式入库并可被风险库检索/处置，满足交付要求中的风险落档条件；该 tool_output 即本次任务的 risk_recorded 证据。","evidence_id":"risk_recorded_clte","identifier":"save_risk_recorded_evidence","tool_call_id":"call_00_8lj2o5n16fkii2u31im81r8t","tool_name":"cybersecurity-risk"}
```

