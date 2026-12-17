# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"cybersecurity-risk 上报成功: operation_status=completed, risk_hash=16b6f389ab3ae15039dd0f1fa4b7c776, 记录 [HIGH] 反射型/DOM 型 XSS — /page 的 name 参数未转义拼入内联 script, target=http://127.0.0.1:33080/page?name=, parameter=name, payload=\";alert('XSS');//, 并附带真实请求/响应报文文件(temp/http-request-4145094587.txt, temp/http-response-221161240.txt)。会话风险库已出现该风险条目, 平台提示不要重复上报。","identifier":"xss_risk_reported","state_delta":"{\"edges\": [{\"from\": \"vuln:xss_127.0.0.1:33080\", \"to\": \"artifact:risk_record_16b6f389\", \"type\": \"enables\"}], \"nodes\": [{\"attributes\": {\"parameter\": \"name\", \"risk_hash\": \"16b6f389ab3ae15039dd0f1fa4b7c776\", \"severity\": \"high\", \"type\": \"xss\"}, \"id\": \"artifact:risk_record_16b6f389\", \"type\": \"artifact\"}]}","tool_call_id":"call_00_f47keretsb1iwg7p33bckpbp","tool_name":"cybersecurity-risk"}
```

