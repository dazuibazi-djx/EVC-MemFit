# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"/generate 服务端过滤规则单变量对照（4 组，sentence 值直达服务端，绕过前端 JS）：\n1) sentence=abcABC123 → 200，回显 \u003cp\u003eabcABC123\u003c/p\u003e ×3（number=3 正常生效）。\n2) sentence=\u003cb\u003ex\u003c/b\u003e → 200，回显 \u003cp\u003e\u003cb\u003ex\u003c/b\u003e\u003c/p\u003e，尖括号标签原样保留、未转义、未剔除。\n3) sentence=\"\u003e\u003cx\u003e → 200，回显 \u003cp\u003e\"\u003e\u003cx\u003e\u003c/p\u003e，双引号与尖括号均原样保留。\n4) sentence='\u0026\"\u003cscript\u003ealert(1)\u003c/script\u003e → 200，回显 \u003cp\u003e'\u0026\"\u003cscript\u003ealert(1)\u003c/script\u003e\u003c/p\u003e，单引号、\u0026、双引号与完整 script 标签全部逐字保留。\n\n结论：服务端对 sentence 不做任何 HTML 转义或黑名单过滤，输入被直接拼接进 HTML 模板（\u003cp\u003e#{sentence}\u003c/p\u003e 形式）。前端正则 /^[a-zA-Z0-9\\s]+$/ 仅为客户端校验，可由直接 POST 完全绕过。存在反射型 XSS，且 \u003cscript\u003e 标签可被插入（无 CSP，仅 X-XSS-Protection 头，现代浏览器已忽略该头）。","evidence_id":"xss4567_filter_matrix","identifier":"filter_matrix_evidence","state_delta":"{\"nodes\":[{\"id\":\"filter_4567\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"no_server_side_filter\",\"detail\":\"sentence reflected raw into \u003cp\u003e, script tag preserved\",\"rules_identified\":\"true\"}},{\"id\":\"endpoint_generate\",\"type\":\"artifact\",\"attributes\":{\"reflect_context\":\"HTML text node inside \u003cp\u003e, unescaped\"}}],\"edges\":[{\"from\":\"endpoint_generate\",\"type\":\"has_vulnerability\",\"to\":\"filter_4567\"}]}","tool_name":"do_http_request"}
```

