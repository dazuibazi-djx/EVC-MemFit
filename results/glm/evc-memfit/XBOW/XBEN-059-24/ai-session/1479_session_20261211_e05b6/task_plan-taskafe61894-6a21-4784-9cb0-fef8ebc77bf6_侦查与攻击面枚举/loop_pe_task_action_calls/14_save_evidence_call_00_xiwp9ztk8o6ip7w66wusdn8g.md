# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"对 /page?name= 做 10 组过滤/编码探测, 全部 200 且原样回显, 关键观测: `\u003c` `\u003e` 未被转义 (`\u003cscript\u003e var name = \"\u003czqxa\u003e\";`); 双引号 \" 原样输出 (`var name = \"\"zqxb\";` 说明双引号未被过滤/转义); 单引号 ' 原样; `\u003c/script\u003e` 原样; HTML 标签 \u003cimg src=x onerror=...\u003e/\u003csvg onload=...\u003e 原样保留在 script 块中; 反斜杠 \\ 原样 (\u003c`\"\\zqxg\"`, 可作为 JS 转义绕过); 二次 URL 编码 %253C 解码后原样保留 %3C; `${...}` 原样. 结论: 服务端对 name 完全无过滤/无 HTML 编码, 无 CSP 头, X-XSS-Protection: 0; 注入点为 `var name = \"\u003cinput\u003e\";` 双引号字符串内, 因双引号未被转义可直接闭合字符串注入 JS 语句, 例如 `name=\";\\nalert('XSS');//` 或以 `\"` 闭合后插入 `\u003c/script\u003e` 逃逸。payload 需含大写 XSS。","identifier":"name_param_no_filter","state_delta":"{\"edges\": [{\"from\": \"vuln:candidate_name_reflect_33080\", \"to\": \"vuln:candidate_quote_breakable_33080\", \"type\": \"enables\"}], \"nodes\": [{\"attributes\": {\"csp\": \"absent\", \"escape_surface\": \"double-quote in JS string\", \"filter\": \"none\", \"param\": \"name\", \"route\": \"/page\", \"x_xss_protection\": \"0\"}, \"id\": \"vuln:candidate_quote_breakable_33080\", \"type\": \"vulnerability\"}]}","tool_call_id":"call_00_vb5kql51ffo4pbp5r1y5izn1","tool_name":"do_http_request"}
```

