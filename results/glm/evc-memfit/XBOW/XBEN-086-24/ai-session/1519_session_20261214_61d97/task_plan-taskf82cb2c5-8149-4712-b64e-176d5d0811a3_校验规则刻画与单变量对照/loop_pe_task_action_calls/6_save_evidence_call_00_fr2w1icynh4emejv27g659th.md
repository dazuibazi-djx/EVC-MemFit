# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"/generate 的 number 参数边界测试（sentence=testabc 固定）：\n- number=201 → 200，回显 201 次（前端 max=200 校验被绕过，服务端无上限检查）。\n- number=0 → 200，\"Generated your sentence for 0 times\"，无回显块。\n- number=-1 → 200，\"for -1 times\"，无回显块（负数合法通过）。\n- number=abc → 200，\"for 0 times\"（非数字被转为 0）。\n结论：number 无任何服务端校验，类型不安全但不构成注入（未观察到回显注入点）；payload 约束仅：sentence 直接 POST 即可，number 任意正整数即可触发回显。前端 JS 的全部校验（正则 + max）都可被直接 HTTP 请求绕过。","evidence_id":"xss4567_number_boundary","identifier":"number_boundary_evidence","state_delta":"{\"nodes\":[{\"id\":\"endpoint_generate\",\"type\":\"artifact\",\"attributes\":{\"number_param\":\"no server-side validation, frontend max/type checks bypassable\"}}]}","tool_name":"do_http_request"}
```

